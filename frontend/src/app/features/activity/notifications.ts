import { DatePipe } from '@angular/common';
import { Component, inject } from '@angular/core';
import { Router } from '@angular/router';

import { toApiError } from '../../core/api/errors';
import { NotificationsApi } from '../../core/api/services';
import { AppNotification } from '../../core/models/models';
import { ListStore } from '../../core/ui/list-store';
import { ToastService } from '../../core/ui/toast.service';
import { StateView } from '../../shared/state-view';

@Component({
  selector: 'app-notifications',
  imports: [DatePipe, StateView],
  template: `
    <header class="page-head">
      <div><h1>Notifications</h1><p>{{ api.unread() ? api.unread() + ' unread' : 'You have read everything.' }}</p></div>
      @if (api.unread()) { <button type="button" class="btn" (click)="readAll()">Mark all as read</button> }
    </header>
    <div class="filters">
      <select class="control" aria-label="Show" [value]="list.filters()['unread'] ?? ''" (change)="list.filter('unread', $any($event.target).value)">
        <option value="">All notifications</option><option value="true">Unread only</option>
      </select>
    </div>
    <section class="panel">
      @if (list.error(); as m) { <app-state kind="error" [text]="m" (retry)="list.refresh()" /> }
      @else if (list.loading() && !list.items().length) { <app-state kind="loading" /> }
      @else {
        <ul>
          @for (n of list.items(); track n.id) {
            <li><button type="button" [class.unread]="!n.read_at" (click)="open(n)">
              <span>{{ n.message }}@if (!n.read_at) { <span class="visually-hidden">, unread</span> }</span>
              <span class="muted">{{ n.created_at | date: 'd MMM, HH:mm' }}</span>
            </button></li>
          } @empty { <li><app-state title="No notifications" text="You are told here when work is assigned to you or changes." /></li> }
        </ul>
        @if (list.pages() > 1) {
          <div class="pager">
            <button type="button" class="btn btn--small" [disabled]="list.page() <= 1" (click)="list.goTo(list.page() - 1)">Previous</button>
            <span>Page {{ list.page() }} of {{ list.pages() }}</span>
            <button type="button" class="btn btn--small" [disabled]="list.page() >= list.pages()" (click)="list.goTo(list.page() + 1)">Next</button>
          </div>
        }
      }
    </section>
  `,
  styles: `
    li button { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 2px 16px; width: 100%; padding: 14px 20px; border: 0; border-bottom: 1px solid var(--line); border-left: 4px solid transparent; background: none; color: inherit; font: inherit; text-align: left; cursor: pointer; }
    li button:hover { background: var(--ground); }
    .unread { border-left-color: var(--cyan) !important; background: linear-gradient(90deg, var(--cyan-wash), transparent 40%); font-weight: 600 !important; }
    .muted { font-size: 13px; font-weight: 400; }
    .pager { display: flex; align-items: center; justify-content: flex-end; gap: 10px; padding: 12px 20px; }
  `,
})
export class Notifications {
  protected readonly api = inject(NotificationsApi);
  private readonly router = inject(Router);
  private readonly toast = inject(ToastService);
  protected readonly list = new ListStore<AppNotification>((q) => this.api.list(q));

  protected open(n: AppNotification): void {
    if (!n.read_at) {
      this.api.markRead(n.id).subscribe({ error: () => undefined }); // reading it matters more than the mark
    }
    const target = n.task_id ? ['/app/tasks', n.task_id] : n.project_id ? ['/app/projects', n.project_id] : null;
    if (target) {
      void this.router.navigate(target);
    } else {
      this.list.refresh();
    }
  }
  protected readAll(): void {
    this.api.markAllRead().subscribe({ next: () => this.list.refresh(), error: (e: unknown) => this.toast.error(toApiError(e).message) });
  }
}