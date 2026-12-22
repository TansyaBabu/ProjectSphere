import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';

import { ProjectsApi } from '../../core/api/services';
import { AuthStore } from '../../core/auth/auth.store';
import { PRIORITIES, PRIORITY_LABELS, PROJECT_STATUSES, PROJECT_STATUS_LABELS } from '../../core/models/labels';
import { Project } from '../../core/models/models';
import { ListStore } from '../../core/ui/list-store';
import { ToastService } from '../../core/ui/toast.service';
import { Avatar } from '../../shared/avatar';
import { Badge } from '../../shared/badge';
import { Cell, Column, DataTable } from '../../shared/data-table';
import { ProjectForm } from './project-form';

@Component({
  selector: 'app-projects',
  imports: [RouterLink, DatePipe, Avatar, DataTable, Cell, Badge, ProjectForm],
  templateUrl: './projects.html',
  styles: `.who { display: inline-flex; align-items: center; gap: 8px; }`,
})
export class Projects implements OnInit {
  private readonly api = inject(ProjectsApi);
  private readonly router = inject(Router);
  private readonly toast = inject(ToastService);
  protected readonly auth = inject(AuthStore);

  /** Query parameter ?new=1 opens the form directly. */
  readonly new = input<string>();
  protected readonly list = new ListStore<Project>((q) => this.api.list(q), { sort: { key: 'created_at', order: 'desc' } });
  protected readonly creating = signal(false);
  protected readonly statuses = PROJECT_STATUSES;
  protected readonly statusLabels = PROJECT_STATUS_LABELS;
  protected readonly priorities = PRIORITIES;
  protected readonly priorityLabels = PRIORITY_LABELS;
  protected readonly columns: Column[] = [
    { key: 'name', label: 'Project', sort: 'name' },
    { key: 'manager', label: 'Manager' },
    { key: 'status', label: 'Status', sort: 'status' },
    { key: 'priority', label: 'Priority', sort: 'priority' },
    { key: 'progress', label: 'Tasks done', end: true },
    { key: 'end', label: 'End date', sort: 'end_date' },
  ];

  ngOnInit(): void {
    this.creating.set(!!this.new() && this.auth.can('project.create'));
  }
  protected close(): void {
    this.creating.set(false);
    if (this.new()) {
      void this.router.navigate([], { queryParams: {} });
    }
  }
  protected created(p: Project): void {
    this.toast.success('Project created');
    void this.router.navigate(['/app/projects', p.id]);
  }
}