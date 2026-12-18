import { Component, OnInit, inject, input } from '@angular/core';

import { TasksApi } from '../../core/api/services';
import { Task } from '../../core/models/models';
import { ListStore } from '../../core/ui/list-store';
import { TaskTable } from './task-table';

/** "My tasks" and "All tasks". The route data says which one this is. */
@Component({
  selector: 'app-tasks',
  imports: [TaskTable],
  template: `
    <header class="page-head">
      <div>
        <h1>{{ mine() ? 'My tasks' : 'All tasks' }}</h1>
        <p>{{ mine() ? 'Everything assigned to you. Change the status as you go.' : 'Tasks of every project you can see. Create new ones on the page of their project.' }}</p>
      </div>
    </header>
    <app-task-table [list]="list" [showAssignee]="!mine()" [emptyText]="mine() ? 'Tasks assigned to you appear here.' : 'Open a project to create its first task.'" />
  `,
})
export class Tasks implements OnInit {
  private readonly api = inject(TasksApi);
  readonly mine = input(false);
  readonly overdue = input<string>();
  protected readonly list = new ListStore<Task>((q) => this.api.list(this.mine() ? { ...q, assignee_id: 'me' } : q), {
    sort: { key: 'due_date', order: 'asc' },
  });

  ngOnInit(): void {
    if (this.overdue()) {
      this.list.filter('overdue', true);
    }
  }
}
