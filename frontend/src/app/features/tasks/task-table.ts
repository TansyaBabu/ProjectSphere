import { DatePipe } from '@angular/common';
import { Component, computed, input, output } from '@angular/core';
import { RouterLink } from '@angular/router';

import { PRIORITIES, PRIORITY_LABELS, TASK_STATUSES, TASK_STATUS_LABELS } from '../../core/models/labels';
import { Task } from '../../core/models/models';
import { ListStore } from '../../core/ui/list-store';
import { Avatar } from '../../shared/avatar';
import { Badge } from '../../shared/badge';
import { Cell, Column, DataTable } from '../../shared/data-table';
import { TaskStatusMenu } from '../../shared/task-status';

/** Task list with its filters, used on the task pages and inside a project. */
@Component({
  selector: 'app-task-table',
  imports: [RouterLink, DatePipe, Avatar, DataTable, Cell, Badge, TaskStatusMenu],
  templateUrl: './task-table.html',
  styles: `.who { display: inline-flex; align-items: center; gap: 8px; } .check { display: inline-flex; align-items: center; gap: 8px; min-height: 40px; padding: 0 8px; } input[type='checkbox'] { width: 18px; height: 18px; accent-color: var(--blue); }`,
})
export class TaskTable {
  readonly list = input.required<ListStore<Task>>();
  readonly showProject = input(true);
  readonly showAssignee = input(true);
  readonly emptyText = input('');
  readonly changed = output<void>();

  protected readonly statuses = TASK_STATUSES;
  protected readonly statusLabels = TASK_STATUS_LABELS;
  protected readonly priorities = PRIORITIES;
  protected readonly priorityLabels = PRIORITY_LABELS;
  protected readonly columns = computed<Column[]>(() => [
    { key: 'title', label: 'Task', sort: 'title' },
    ...(this.showAssignee() ? [{ key: 'assignee', label: 'Assigned to' }] : []),
    { key: 'priority', label: 'Priority', sort: 'priority' },
    { key: 'due', label: 'Due', sort: 'due_date' },
    { key: 'status', label: 'Status', sort: 'status' },
  ]);

  protected moved(): void {
    this.list().refresh();
    this.changed.emit();
  }
}