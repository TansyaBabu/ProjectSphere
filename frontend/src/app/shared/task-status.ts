import { Component, inject, input, output, signal } from '@angular/core';

import { toApiError } from '../core/api/errors';
import { TasksApi } from '../core/api/services';
import { TASK_STATUSES, TASK_STATUS_LABELS } from '../core/models/labels';
import { Task, TaskStatus } from '../core/models/models';
import { ToastService } from '../core/ui/toast.service';
import { Badge } from './badge';

/** The status of a task: a menu for those who may move it, a badge for everyone else. */
@Component({
  selector: 'app-task-status',
  imports: [Badge],
  template: `
    @if (task().can_move) {
      <select class="control" [attr.aria-label]="'Status of ' + task().title" [value]="task().status" [disabled]="busy()" (change)="move($any($event.target))">
        @for (s of statuses; track s) { <option [value]="s" [selected]="s === task().status">{{ labels[s] }}</option> }
      </select>
    } @else {
      <app-badge [value]="task().status" />
    }
  `,
  styles: `.control { width: auto; min-height: 34px; padding: 4px 8px; font-size: 14px; }`,
})
export class TaskStatusMenu {
  private readonly api = inject(TasksApi);
  private readonly toast = inject(ToastService);
  readonly task = input.required<Task>();
  readonly moved = output<Task>();
  protected readonly busy = signal(false);
  protected readonly statuses = TASK_STATUSES;
  protected readonly labels = TASK_STATUS_LABELS;

  protected move(select: HTMLSelectElement): void {
    const status = select.value as TaskStatus;
    this.busy.set(true);
    this.api.setStatus(this.task().id, status).subscribe({
      next: (task) => {
        this.busy.set(false);
        this.toast.success(`Moved to ${this.labels[status].toLowerCase()}`);
        this.moved.emit(task);
      },
      error: (err: unknown) => {
        this.busy.set(false);
        select.value = this.task().status; // show the real status again
        this.toast.error(toApiError(err).message);
      },
    });
  }
}
