import { HttpTestingController } from '@angular/common/http/testing';
import { Component } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Observable, Subject, throwError } from 'rxjs';

import { Query } from '../core/api/api.service';
import { Page } from '../core/models/models';
import { ListStore } from '../core/ui/list-store';
import { sampleProject, sampleTask, testProviders } from '../testing';
import { Badge } from './badge';
import { Cell, DataTable } from './data-table';
import { ProjectTrack, elapsed } from './project-track';
import { TaskStatusMenu } from './task-status';

interface Row { id: string; name: string }
let load: (q: Query) => Observable<Page<Row>>;

@Component({
  imports: [DataTable, Cell],
  template: `<app-table [store]="list" caption="Rows" emptyTitle="No rows" [columns]="[{ key: 'name', label: 'Name', sort: 'name' }]">
    <ng-template appCell="name" [appCellOf]="list.items()" let-r><b>{{ r.name }}</b></ng-template></app-table>`,
})
class Host {
  readonly list = new ListStore<Row>((q) => load(q), {}, 2);
}

const tick = () => new Promise((r) => setTimeout(r, 5));

describe('DataTable with ListStore', () => {
  let fixture: ComponentFixture<Host>;
  let queries: Query[];
  let answers: Subject<Page<Row>>[];
  const text = () => (fixture.nativeElement as HTMLElement).textContent;
  const button = (name: string) =>
    [...(fixture.nativeElement as HTMLElement).querySelectorAll('button')].find((b) => b.textContent!.includes(name))!;
  const answer = async (names: string[], total = names.length, request = answers.at(-1)!) => {
    request.next({ items: names.map((name) => ({ id: name, name })), total, page: 1, page_size: 2 });
    await fixture.whenStable();
  };

  beforeEach(async () => {
    queries = [];
    answers = [];
    load = (q) => {
      queries.push(q);
      answers.push(new Subject());
      return answers.at(-1)!;
    };
    fixture = TestBed.createComponent(Host);
    fixture.detectChanges();
    await tick();
  });

  it('goes from loading to rows, and pages through them', async () => {
    expect(text()).toContain('Loading');
    await answer(['Ann', 'Ben'], 3);
    expect(text()).toContain('1 to 2 of 3');
    button('Next').click();
    await tick();
    expect(queries.at(-1)).toMatchObject({ page: 2, page_size: 2 });
    await answer(['Cy'], 3);
    expect(text()).toContain('3 to 3 of 3');
    expect(button('Next').disabled).toBe(true);
  });

  it('sorts on the server and reports the direction', async () => {
    await answer(['Ann']);
    for (const order of ['asc', 'desc']) {
      button('Name').click();
      await tick();
      expect(queries.at(-1)).toMatchObject({ sort: 'name', order });
      await answer(['Ann']);
    }
    expect(fixture.nativeElement.querySelector('th').getAttribute('aria-sort')).toBe('descending');
  });

  it('tells an empty list from a filter without matches', async () => {
    await answer([]);
    expect(text()).toContain('No rows');
    fixture.componentInstance.list.filter('status', 'done');
    await tick();
    expect(queries.at(-1)).toMatchObject({ status: 'done', page: 1 });
    await answer([]);
    expect(text()).toContain('No matches');
    button('Clear filters').click();
    await tick();
    expect(queries.at(-1)).not.toHaveProperty('status');
  });

  it('ignores the late answer of an older request', async () => {
    const old = answers.at(-1)!;
    fixture.componentInstance.list.refresh();
    await tick();
    await answer(['New']);
    await answer(['Old'], 1, old);
    expect(text()).toContain('New');
    expect(text()).not.toContain('Old');
  });

  it('shows an error and loads again on request', async () => {
    const good = load;
    load = () => throwError(() => new Error('x'));
    fixture.componentInstance.list.refresh();
    await tick();
    await fixture.whenStable();
    expect(text()).toContain('This could not be loaded');
    load = good;
    button('Try again').click();
    await tick();
    await answer(['Back']);
    expect(text()).toContain('Back');
  });
});

describe('small components', () => {
  beforeEach(() => TestBed.configureTestingModule({ providers: testProviders }));

  it('names statuses in words', async () => {
    const f = TestBed.createComponent(Badge);
    f.componentRef.setInput('value', 'in_review');
    await f.whenStable();
    expect(f.nativeElement.textContent).toBe('In review');
    expect(f.nativeElement.dataset.tone).toBe('violet');
  });

  it('works out how much of the planned time has passed', () => {
    const at = (d: string) => new Date(d + 'T00:00:00Z');
    expect(elapsed('2026-01-01', '2026-01-10', at('2026-01-06'))).toBe(50);
    expect(elapsed('2026-01-01', '2026-01-10', at('2025-01-01'))).toBe(0);
    expect(elapsed('2026-01-01', '2026-01-10', at('2027-01-01'))).toBe(100);
    expect(elapsed(null, '2026-01-10')).toBeNull();
  });

  it('marks a project as late only when work trails time', async () => {
    const f = TestBed.createComponent(ProjectTrack);
    f.componentRef.setInput('project', { ...sampleProject, start_date: '2020-01-01', end_date: '2020-02-01' });
    await f.whenStable();
    expect(f.nativeElement.textContent).toContain('Behind schedule');
    f.componentRef.setInput('project', { ...sampleProject, start_date: '2020-01-01', end_date: '2020-02-01', progress: 100 });
    await f.whenStable();
    expect(f.nativeElement.textContent).toContain('On schedule');
  });

  it('offers the status menu only to those who may move the task', async () => {
    const f = TestBed.createComponent(TaskStatusMenu);
    f.componentRef.setInput('task', { ...sampleTask, can_move: false });
    await f.whenStable();
    expect(f.nativeElement.querySelector('select')).toBeNull();
    f.componentRef.setInput('task', sampleTask);
    await f.whenStable();
    const select = f.nativeElement.querySelector('select') as HTMLSelectElement;
    select.value = 'done';
    select.dispatchEvent(new Event('change'));
    const req = TestBed.inject(HttpTestingController).expectOne('/api/v1/tasks/t1/status');
    expect(req.request.body).toEqual({ status: 'done' });
    req.flush({ error: { code: 'forbidden', message: 'No' } }, { status: 403, statusText: 'Forbidden' });
    expect(select.value).toBe('todo'); // a refused change is taken back
  });
});
