import { Component, OnInit, computed, inject, input, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';

import { toApiError } from '../../core/api/errors';
import { ProjectsApi, TasksApi, UsersApi } from '../../core/api/services';
import { AuthStore } from '../../core/auth/auth.store';
import { ROLE_LABELS } from '../../core/models/labels';
import { Permission, Project, Task, User, UserRef } from '../../core/models/models';
import { ConfirmService } from '../../core/ui/confirm.service';
import { ListStore } from '../../core/ui/list-store';
import { ToastService } from '../../core/ui/toast.service';
import { Avatar } from '../../shared/avatar';
import { Badge } from '../../shared/badge';
import { ProjectTrack } from '../../shared/project-track';
import { StateView } from '../../shared/state-view';
import { TaskForm } from '../tasks/task-form';
import { TaskTable } from '../tasks/task-table';
import { ProjectForm } from './project-form';

@Component({
  selector: 'app-project-detail',
  imports: [RouterLink, Avatar, Badge, ProjectTrack, StateView, TaskForm, TaskTable, ProjectForm],
  templateUrl: './project-detail.html',
  styleUrl: './project-detail.scss',
})
export class ProjectDetail implements OnInit {
  private readonly api = inject(ProjectsApi);
  private readonly tasksApi = inject(TasksApi);
  private readonly users = inject(UsersApi);
  private readonly router = inject(Router);
  private readonly toast = inject(ToastService);
  private readonly confirm = inject(ConfirmService);
  protected readonly auth = inject(AuthStore);
  readonly id = input.required<string>();

  protected readonly project = signal<Project | null>(null);
  protected readonly error = signal<string | null>(null);
  protected readonly dialog = signal<'edit' | 'task' | null>(null);
  protected readonly directory = signal<User[]>([]);
  protected readonly roles = ROLE_LABELS;
  /** Requests start after the route input is set, so reading id() here is safe. */
  protected readonly tasks = new ListStore<Task>((q) => this.tasksApi.list({ ...q, project_id: this.id() }), {
    sort: { key: 'due_date', order: 'asc' },
  });

  /** People who can still be added. */
  protected readonly candidates = computed(() => {
    const p = this.project();
    const inside = new Set([p?.manager?.id, ...(p?.members ?? []).map((m) => m.id)]);
    return this.directory().filter((u) => !inside.has(u.id));
  });

  ngOnInit(): void {
    this.load();
  }

  protected load(): void {
    this.error.set(null);
    this.api.get(this.id()).subscribe({
      next: (p) => {
        this.project.set(p);
        if (this.may('project.members') && !this.directory().length) {
          this.users.list({ active: true, page_size: 100 }).subscribe({ next: (u) => this.directory.set(u.items) });
        }
      },
      error: (e: unknown) => this.error.set(toApiError(e).message),
    });
  }

  /** The same rule as the server: services.mayIn. */
  protected may(permission: Permission): boolean {
    const p = this.project();
    if (!p || !this.auth.can(permission)) {
      return false;
    }
    return !this.auth.hasRole('project_manager') || p.manager?.id === this.auth.user()?.id;
  }

  protected saved(p: Project): void {
    this.project.set(p);
    this.dialog.set(null);
    this.toast.success('Project saved');
  }
  protected taskSaved(): void {
    this.dialog.set(null);
    this.toast.success('Task created');
    this.changed();
  }
  protected changed(): void {
    this.tasks.refresh();
    this.load();
  }

  protected add(select: HTMLSelectElement): void {
    const userId = select.value;
    if (!userId) {
      return;
    }
    this.api.addMember(this.id(), userId).subscribe({
      next: (p) => {
        this.project.set(p);
        this.toast.success('Member added');
      },
      error: (e: unknown) => this.fail(e),
    });
    select.value = '';
  }
  protected async removeMember(m: UserRef): Promise<void> {
    if (await this.confirm.ask({ title: `Remove ${m.name}?`, message: 'They lose access to this project.', action: 'Remove member', danger: true })) {
      this.api.removeMember(this.id(), m.id).subscribe({
        next: () => {
          this.toast.success('Member removed');
          this.load();
        },
        error: (e: unknown) => this.fail(e),
      });
    }
  }
  protected async remove(p: Project): Promise<void> {
    if (await this.confirm.ask({
      title: `Delete ${p.name}?`, message: `This also deletes its ${p.task_count} tasks with all comments and files. It cannot be undone.`,
      action: 'Delete project', danger: true,
    })) {
      this.api.remove(p.id).subscribe({
        next: () => {
          this.toast.success('Project deleted');
          void this.router.navigate(['/app/projects']);
        },
        error: (e: unknown) => this.fail(e),
      });
    }
  }
  private fail(e: unknown): void {
    this.toast.error(toApiError(e).fields?.['user_id'] ?? toApiError(e).message);
  }
}