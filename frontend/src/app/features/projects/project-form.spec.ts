import { HttpTestingController } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { AuthStore } from '../../core/auth/auth.store';
import { Project } from '../../core/models/models';
import { loginResponse, sampleProject, testProviders } from '../../testing';
import { ProjectForm } from './project-form';

describe('ProjectForm', () => {
  let fixture: ComponentFixture<ProjectForm>;
  let http: HttpTestingController;
  let saved: Project | undefined;
  const text = () => (fixture.nativeElement as HTMLElement).textContent;
  const type = (name: string, value: string) => {
    const input = fixture.nativeElement.querySelector(`[formControlName=${name}]`) as HTMLInputElement;
    input.value = value;
    input.dispatchEvent(new Event('input'));
  };
  const submit = async () => {
    fixture.nativeElement.querySelector('form').dispatchEvent(new Event('submit'));
    await fixture.whenStable();
  };
  const open = async (project?: Project) => {
    fixture = TestBed.createComponent(ProjectForm);
    saved = undefined;
    fixture.componentInstance.saved.subscribe((p) => (saved = p));
    if (project) {
      fixture.componentRef.setInput('project', project);
    }
    fixture.detectChanges();
    http.expectOne((r) => r.url === '/api/v1/users').flush({
      items: [{ id: 'u1', name: 'Asha Rao', role: 'project_manager' }, { id: 'u2', name: 'Tim', role: 'team_member' }], total: 2, page: 1, page_size: 100 });
    await fixture.whenStable();
  };

  beforeEach(() => {
    TestBed.configureTestingModule({ providers: testProviders });
    http = TestBed.inject(HttpTestingController);
    TestBed.inject(AuthStore).login('a', 'b').subscribe();
    http.expectOne('/api/v1/auth/login').flush(loginResponse('project_manager', ['project.create']));
  });
  afterEach(() => http.verify());

  it('offers only people who can manage, and the creator by default', async () => {
    await open();
    const select = fixture.nativeElement.querySelector('[formControlName=manager_id]') as HTMLSelectElement;
    expect([...select.options].map((o) => o.text.trim())).toEqual(['Choose a person', 'Asha Rao']);
    expect(select.value).toBe('u1');
  });

  it('stops an end date before the start date', async () => {
    await open();
    type('name', 'Metro');
    type('code', 'METRO');
    type('start_date', '2026-03-02');
    type('end_date', '2026-03-01');
    await submit();
    expect(text()).toContain('The end date must be on or after the start date');
  });

  it('creates a project and sends empty dates as null', async () => {
    await open();
    type('name', 'Metro');
    type('code', 'METRO');
    await submit();
    const req = http.expectOne({ method: 'POST', url: '/api/v1/projects' });
    expect(req.request.body).toMatchObject({ name: 'Metro', code: 'METRO', start_date: null, end_date: null, manager_id: 'u1' });
    req.flush(sampleProject);
    expect(saved).toEqual(sampleProject);
  });

  it('puts a server message on its field when editing', async () => {
    await open(sampleProject);
    await submit();
    http.expectOne({ method: 'PUT', url: '/api/v1/projects/p1' }).flush(
      { error: { code: 'validation_failed', message: 'Some fields need attention', fields: { code: 'Another project already uses this code' } } },
      { status: 422, statusText: 'Unprocessable' });
    await fixture.whenStable();
    expect(text()).toContain('Another project already uses this code');
    expect(saved).toBeUndefined();
  });
});
