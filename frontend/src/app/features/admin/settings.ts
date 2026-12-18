import { Component, inject, signal } from '@angular/core';
import { NonNullableFormBuilder, Validators } from '@angular/forms';
import { finalize } from 'rxjs';

import { applyServerErrors, toApiError } from '../../core/api/errors';
import { PlatformApi } from '../../core/api/services';
import { ToastService } from '../../core/ui/toast.service';
import { required } from '../../core/ui/validators';
import { FORM_KIT } from '../../shared/form-kit';
import { StateView } from '../../shared/state-view';

@Component({
  selector: 'app-platform-settings',
  imports: [...FORM_KIT, StateView],
  template: `
    <header class="page-head"><div><h1>Platform settings</h1><p>These apply to every organization.</p></div></header>
    @if (ready()) {
      <form class="panel panel-body form" [formGroup]="form" (ngSubmit)="save()">
        @if (error(); as m) { <p class="notice notice--error" role="alert">{{ m }}</p> }
        <div class="form-row">
          <app-field label="Platform name" hint="Shown on the sign-in page" [control]="form.controls.platform_name"><input class="control" formControlName="platform_name" /></app-field>
          <app-field label="Support email" hint="Shown on the sign-in page" [control]="form.controls.support_email"><input class="control" type="email" formControlName="support_email" /></app-field>
          <app-field label="Largest upload (MB)" hint="From 1 to 50" [control]="form.controls.max_upload_mb"><input class="control" type="number" formControlName="max_upload_mb" /></app-field>
          <app-field label="Session length (hours)" hint="From 1 to 72. Applies from the next sign-in" [control]="form.controls.session_hours"><input class="control" type="number" formControlName="session_hours" /></app-field>
        </div>
        <div class="form-actions"><button type="submit" class="btn btn--primary" [disabled]="busy()">Save settings</button></div>
      </form>
    } @else {
      <app-state [kind]="error() ? 'error' : 'loading'" [text]="error() ?? ''" (retry)="load()" />
    }
  `,
})
export class PlatformSettings {
  private readonly api = inject(PlatformApi);
  private readonly toast = inject(ToastService);
  protected readonly ready = signal(false);
  protected readonly busy = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly form = inject(NonNullableFormBuilder).group({
    platform_name: ['', [required, Validators.maxLength(60)]],
    support_email: ['', [required, Validators.email]],
    max_upload_mb: [10, [Validators.required, Validators.min(1), Validators.max(50)]],
    session_hours: [8, [Validators.required, Validators.min(1), Validators.max(72)]],
  });

  constructor() {
    this.load();
  }
  protected load(): void {
    this.error.set(null);
    this.api.settings().subscribe({
      next: (s) => {
        this.form.setValue(s);
        this.ready.set(true);
      },
      error: (e: unknown) => this.error.set(toApiError(e).message),
    });
  }
  protected save(): void {
    this.form.markAllAsTouched();
    if (this.form.invalid) {
      return;
    }
    this.busy.set(true);
    this.error.set(null);
    this.api.updateSettings(this.form.getRawValue()).pipe(finalize(() => this.busy.set(false))).subscribe({
      next: () => this.toast.success('Settings saved'),
      error: (e: unknown) => this.error.set(applyServerErrors(this.form, e)),
    });
  }
}
