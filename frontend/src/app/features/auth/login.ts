import { Component, inject, input, signal } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { NonNullableFormBuilder, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { catchError, finalize, of } from 'rxjs';

import { applyServerErrors } from '../../core/api/errors';
import { PlatformApi } from '../../core/api/services';
import { AuthStore } from '../../core/auth/auth.store';
import { required } from '../../core/ui/validators';
import { FORM_KIT } from '../../shared/form-kit';

/** The one sign-in page for every role. The server decides where each user goes next. */
@Component({
  selector: 'app-login',
  imports: [...FORM_KIT],
  templateUrl: './login.html',
  styleUrl: './login.scss',
})
export class Login {
  private readonly auth = inject(AuthStore);
  private readonly router = inject(Router);
  readonly returnUrl = input<string>();

  protected readonly platform = toSignal(inject(PlatformApi).publicSettings().pipe(catchError(() => of(null))));
  protected readonly busy = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly form = inject(NonNullableFormBuilder).group({
    email: ['', [required, Validators.email]],
    password: ['', required],
  });

  protected submit(): void {
    this.form.markAllAsTouched();
    if (this.form.invalid || this.busy()) {
      return;
    }
    this.busy.set(true);
    this.error.set(null);
    const { email, password } = this.form.getRawValue();
    this.auth
      .login(email.trim(), password)
      .pipe(finalize(() => this.busy.set(false)))
      .subscribe({
        next: (res) => void this.router.navigateByUrl(this.target(res.redirect)),
        error: (err: unknown) => this.error.set(applyServerErrors(this.form, err)),
      });
  }

  /** Goes back to the page asked for, if it is in this user's area. */
  private target(redirect: string): string {
    const area = redirect.startsWith('/admin/') ? '/admin/' : '/app/';
    const wanted = this.returnUrl();
    return wanted?.startsWith(area) ? wanted : redirect;
  }
}
