import { Component, OnInit, inject, input, output, signal } from '@angular/core';
import { NonNullableFormBuilder, Validators } from '@angular/forms';
import { finalize } from 'rxjs';

import { applyServerErrors, toApiError } from '../../core/api/errors';
import { ProjectsApi, TasksApi } from '../../core/api/services';
import { PRIORITIES, PRIORITY_LABELS, TASK_STATUSES, TASK_STATUS_LABELS } from '../../core/models/labels';
import { Priority, Task, TaskStatus, UserRef } from '../../core/models/models';
import { required } from '../../core/ui/validators';
import { Dialog } from '../../shared/dialog';
import { FORM_KIT } from '../../shared/form-kit';

/** Creates a task in a project, or edits the one given. */
@Component({
  selector: 'app-task-form',
  imports: [...FORM_KIT, Dialog],
  templateUrl: './task-form.html',
})
export class TaskForm implements OnInit {
  private readonly api = inject(TasksApi);
  private readonly projects = inject(ProjectsApi);
  readonly projectId = input.required<string>();
  readonly task = input<Task>();
  readonly saved = output<Task>();
  readonly closed = output<void>();

  protected readonly people = signal<UserRef[]>([]);
  protected readonly busy = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly statuses = TASK_STATUSES;
  protected readonly statusLabels = TASK_STATUS_LABELS;
  protected readonly priorities = PRIORITIES;
  protected readonly priorityLabels = PRIORITY_LABELS;

  protected readonly form = inject(NonNullableFormBuilder).group({
    title: ['', [required, Validators.maxLength(200)]],
    description: ['', Validators.maxLength(8000)],
    status: ['todo' as TaskStatus],
    priority: ['medium' as Priority],
    due_date: [''],
    assignee_id: [''],
  });

  ngOnInit(): void {
    const t = this.task();
    if (t) {
      this.form.patchValue({ ...t, due_date: t.due_date ?? '', assignee_id: t.assignee?.id ?? '' });
    }
    this.projects.get(this.projectId()).subscribe({
      next: (p) => {
        const all = [p.manager, ...(p.members ?? []), t?.assignee].filter((u): u is UserRef => !!u && (u.active || u.id === t?.assignee?.id));
        this.people.set([...new Map(all.map((u) => [u.id, u])).values()]);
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
    const body = { ...v, due_date: v.due_date || null, assignee_id: v.assignee_id || null };
    const t = this.task();
    this.busy.set(true);
    this.error.set(null);
    (t ? this.api.update(t.id, body) : this.api.create(this.projectId(), body)).pipe(finalize(() => this.busy.set(false))).subscribe({
      next: (saved) => this.saved.emit(saved),
      error: (e: unknown) => this.error.set(applyServerErrors(this.form, e)),
    });
  }
}
