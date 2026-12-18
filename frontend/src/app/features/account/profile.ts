import { Component, inject, signal } from '@angular/core';
import { NonNullableFormBuilder, Validators } from '@angular/forms';
import { finalize } from 'rxjs';

import { applyServerErrors } from '../../core/api/errors';
import { AuthStore } from '../../core/auth/auth.store';
import { ROLE_LABELS } from '../../core/models/labels';
import { ToastService } from '../../core/ui/toast.service';
import { password, phone, required } from '../../core/ui/validators';
import { FORM_KIT } from '../../shared/form-kit';

@Component({
  selector: 'app-profile',
  imports: [...FORM_KIT],
  templateUrl: './profile.html',
  styles: `.columns { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 380px), 1fr)); gap: 20px; align-items: start; }`,
})
export class Profile {
  protected readonly auth = inject(AuthStore);
  private readonly toast = inject(ToastService);
  private readonly fb = inject(NonNullableFormBuilder);
  protected readonly roles = ROLE_LABELS;
  protected readonly busy = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly passwordError = signal<string | null>(null);

  protected readonly form = this.fb.group({
    name: [this.auth.user()?.name ?? '', [required, Validators.maxLength(120)]],
    job_title: [this.auth.user()?.job_title ?? '', Validators.maxLength(120)],
    phone: [this.auth.user()?.phone ?? '', phone],
  });
  protected readonly passwordForm = this.fb.group({
    current_password: ['', required],
    new_password: ['', [required, password]],
  });

  protected save(): void {
    this.form.markAllAsTouched();
    if (this.form.invalid) {
      return;
    }
    this.busy.set(true);
    this.error.set(null);
    this.auth.updateProfile(this.form.getRawValue()).pipe(finalize(() => this.busy.set(false))).subscribe({
      next: () => this.toast.success('Profile saved'),
      error: (err: unknown) => this.error.set(applyServerErrors(this.form, err)),
    });
  }

  protected changePassword(): void {
    this.passwordForm.markAllAsTouched();
    if (this.passwordForm.invalid) {
      return;
    }
    this.busy.set(true);
    this.passwordError.set(null);
    const v = this.passwordForm.getRawValue();
    this.auth.changePassword(v.current_password, v.new_password).pipe(finalize(() => this.busy.set(false))).subscribe({
      next: () => {
        this.passwordForm.reset();
        this.toast.success('Password changed. Other devices are signed out');
      },
      error: (err: unknown) => this.passwordError.set(applyServerErrors(this.passwordForm, err)),
    });
  }
}
