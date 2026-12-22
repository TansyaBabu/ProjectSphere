import { DatePipe } from '@angular/common';
import { Component, effect, inject, input, signal, untracked } from '@angular/core';
import { NonNullableFormBuilder, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';

import { toApiError } from '../../core/api/errors';
import { TasksApi } from '../../core/api/services';
import { AuthStore } from '../../core/auth/auth.store';
import { Attachment, Task, TaskComment } from '../../core/models/models';
import { ConfirmService } from '../../core/ui/confirm.service';
import { ToastService } from '../../core/ui/toast.service';
import { required } from '../../core/ui/validators';
import { Avatar } from '../../shared/avatar';
import { Badge } from '../../shared/badge';
import { FileSizePipe } from '../../shared/file-size.pipe';
import { FORM_KIT } from '../../shared/form-kit';
import { StateView } from '../../shared/state-view';
import { TaskStatusMenu } from '../../shared/task-status';
import { TaskForm } from './task-form';

@Component({
  selector: 'app-task-detail',
  imports: [...FORM_KIT, RouterLink, DatePipe, Avatar, Badge, FileSizePipe, StateView, TaskStatusMenu, TaskForm],
  templateUrl: './task-detail.html',
  styleUrl: './task-detail.scss',
})
export class TaskDetail {
  private readonly api = inject(TasksApi);
  private readonly router = inject(Router);
  private readonly toast = inject(ToastService);
  private readonly confirm = inject(ConfirmService);
  protected readonly auth = inject(AuthStore);
  readonly id = input.required<string>();

  protected readonly task = signal<Task | null>(null);
  protected readonly error = signal<string | null>(null);
  protected readonly comments = signal<TaskComment[]>([]);
  protected readonly commentTotal = signal(0);
  protected readonly files = signal<Attachment[]>([]);
  protected readonly editing = signal(false);
  protected readonly posting = signal(false);
  protected readonly uploading = signal(false);
  private commentPage = 1;
  protected readonly form = inject(NonNullableFormBuilder).group({ body: ['', [required, Validators.maxLength(4000)]] });

  constructor() {
    // A notification can lead from one task to another while this page stays open.
    effect(() => {
      this.id();
      untracked(() => this.load());
    });
  }

  protected load(): void {
    this.error.set(null);
    this.task.set(null);
    const id = this.id();
    this.api.get(id).subscribe({ next: (t) => this.task.set(t), error: (e: unknown) => this.error.set(toApiError(e).message) });
    this.comments.set([]);
    this.commentPage = 1;
    this.loadComments();
    this.api.attachments(id).subscribe({ next: (f) => this.files.set(f), error: () => this.files.set([]) });
  }
  private loadComments(): void {
    this.api.comments(this.id(), this.commentPage).subscribe({
      next: (page) => {
        this.comments.update((all) => [...all, ...page.items]);
        this.commentTotal.set(page.total);
      },
      error: () => this.commentTotal.set(0), // the page already shows why the task cannot be loaded
    });
  }
  protected moreComments(): void {
    this.commentPage++;
    this.loadComments();
  }

  protected saved(t: Task): void {
    this.task.set(t);
    this.editing.set(false);
    this.toast.success('Task saved');
  }
  protected async remove(t: Task): Promise<void> {
    if (await this.confirm.ask({ title: 'Delete this task?', message: `“${t.title}” is deleted with its comments and files. This cannot be undone.`, action: 'Delete task', danger: true })) {
      this.api.remove(t.id).subscribe({
        next: () => {
          this.toast.success('Task deleted');
          void this.router.navigate(['/app/projects', t.project?.id]);
        },
        error: (e: unknown) => this.toast.error(toApiError(e).message),
      });
    }
  }

  protected post(): void {
    this.form.markAllAsTouched();
    if (this.form.invalid) {
      return;
    }
    this.posting.set(true);
    this.api.addComment(this.id(), this.form.getRawValue().body).pipe(finalize(() => this.posting.set(false))).subscribe({
      next: (c) => {
        this.comments.update((all) => [...all, c]);
        this.commentTotal.update((n) => n + 1);
        this.form.reset();
      },
      error: (e: unknown) => this.toast.error(toApiError(e).message),
    });
  }
  protected async removeComment(c: TaskComment): Promise<void> {
    if (await this.confirm.ask({ title: 'Delete this comment?', message: 'This cannot be undone.', action: 'Delete comment', danger: true })) {
      this.api.removeComment(c.id).subscribe({
        next: () => {
          this.comments.update((all) => all.filter((x) => x.id !== c.id));
          this.commentTotal.update((n) => n - 1);
        },
        error: (e: unknown) => this.toast.error(toApiError(e).message),
      });
    }
  }

  protected upload(input: HTMLInputElement): void {
    const file = input.files?.[0];
    if (!file) {
      return;
    }
    this.uploading.set(true);
    this.api.upload(this.id(), file).pipe(finalize(() => this.uploading.set(false))).subscribe({
      next: (a) => {
        this.files.update((all) => [a, ...all]);
        this.toast.success(`${a.file_name} uploaded`);
      },
      error: (e: unknown) => this.toast.error(toApiError(e).fields?.['file'] ?? toApiError(e).message),
    });
    input.value = ''; // so the same file can be chosen again
  }
  /** Files need the token, so they are fetched and then handed to the browser. */
  protected download(a: Attachment): void {
    this.api.download(a.id).subscribe({
      next: (blob) => {
        const url = URL.createObjectURL(blob);
        const link = document.createElement('a');
        link.href = url;
        link.download = a.file_name;
        link.click();
        setTimeout(() => URL.revokeObjectURL(url), 10_000);
      },
      error: () => this.toast.error('The file could not be downloaded'),
    });
  }
  protected async removeFile(a: Attachment): Promise<void> {
    if (await this.confirm.ask({ title: `Delete ${a.file_name}?`, message: 'This cannot be undone.', action: 'Delete file', danger: true })) {
      this.api.removeAttachment(a.id).subscribe({
        next: () => this.files.update((all) => all.filter((x) => x.id !== a.id)),
        error: (e: unknown) => this.toast.error(toApiError(e).message),
      });
    }
  }
}