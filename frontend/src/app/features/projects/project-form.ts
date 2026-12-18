import { Component, OnInit, inject, input, output, signal } from '@angular/core';
import { NonNullableFormBuilder, Validators } from '@angular/forms';
import { finalize } from 'rxjs';

import { applyServerErrors, toApiError } from '../../core/api/errors';
import { ProjectsApi, UsersApi } from '../../core/api/services';
import { AuthStore } from '../../core/auth/auth.store';
import { PRIORITIES, PRIORITY_LABELS, PROJECT_STATUSES, PROJECT_STATUS_LABELS } from '../../core/models/labels';
import { Priority, Project, ProjectStatus, User } from '../../core/models/models';
import { dateOrder, projectCode, required } from '../../core/ui/validators';
import { Dialog } from '../../shared/dialog';
import { FORM_KIT } from '../../shared/form-kit';

/** Creates a project, or edits the one given. */
@Component({
  selector: 'app-project-form',
  imports: [...FORM_KIT, Dialog],
  templateUrl: './project-form.html',
})
export class ProjectForm implements OnInit {
  private readonly api = inject(ProjectsApi);
  private readonly users = inject(UsersApi);
  private readonly auth = inject(AuthStore);
  readonly project = input<Project>();
  readonly saved = output<Project>();
  readonly closed = output<void>();

  protected readonly managers = signal<Pick<User, 'id' | 'name'>[]>([]);
  protected readonly busy = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly statuses = PROJECT_STATUSES;
  protected readonly statusLabels = PROJECT_STATUS_LABELS;
  protected readonly priorities = PRIORITIES;
  protected readonly priorityLabels = PRIORITY_LABELS;

  protected readonly form = inject(NonNullableFormBuilder).group(
    {
      name: ['', [required, Validators.maxLength(150)]],
      code: ['', [required, projectCode]],
      description: ['', Validators.maxLength(4000)],
      status: ['planning' as ProjectStatus],
      priority: ['medium' as Priority],
      start_date: [''],
      end_date: [''],
      manager_id: ['', required],
    },
    { validators: dateOrder('start_date', 'end_date') },
  );

  ngOnInit(): void {
    const p = this.project();
    if (p) {
      this.form.patchValue({ ...p, start_date: p.start_date ?? '', end_date: p.end_date ?? '', manager_id: p.manager?.id ?? '' });
    } else if (this.auth.hasRole('org_admin', 'project_manager')) {
      this.form.controls.manager_id.setValue(this.auth.user()?.id ?? '');
    }
    this.users.list({ active: true, page_size: 100 }).subscribe({
      next: (page) => {
        const able: Pick<User, 'id' | 'name'>[] = page.items.filter((u) => u.role !== 'team_member');
        const current = p?.manager;
        this.managers.set(current && !able.some((u) => u.id === current.id) ? [current, ...able] : able);
      },
      error: (e: unknown) => this.error.set(toApiError(e).message),
    });
  }

  protected save(): void {
    this.form.markAllAsTouched();
    if (this.form.invalid) {
      return;
    }
    const v = this.form.getRawValue();
    const body = { ...v, start_date: v.start_date || null, end_date: v.end_date || null };
    const p = this.project();
    this.busy.set(true);
    this.error.set(null);
    (p ? this.api.update(p.id, body) : this.api.create(body)).pipe(finalize(() => this.busy.set(false))).subscribe({
      next: (saved) => this.saved.emit(saved),
      error: (e: unknown) => this.error.set(applyServerErrors(this.form, e)),
    });
  }
}
