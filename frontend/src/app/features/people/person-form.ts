import { Component, OnInit, inject, input, output, signal } from '@angular/core';
import { NonNullableFormBuilder, Validators } from '@angular/forms';
import { finalize } from 'rxjs';

import { applyServerErrors } from '../../core/api/errors';
import { UsersApi } from '../../core/api/services';
import { AuthStore } from '../../core/auth/auth.store';
import { ROLE_LABELS, TENANT_ROLES } from '../../core/models/labels';
import { TenantRole, User } from '../../core/models/models';
import { password, phone, required } from '../../core/ui/validators';
import { Dialog } from '../../shared/dialog';
import { FORM_KIT } from '../../shared/form-kit';

/** Adds a person, or edits the one given. */
@Component({
  selector: 'app-person-form',
  imports: [...FORM_KIT, Dialog],
  template: `
    <app-dialog [heading]="user() ? 'Edit person' : 'Add person'" (closed)="closed.emit()">
      <form class="form" [formGroup]="form" (ngSubmit)="save()">
        @if (error(); as m) { <p class="notice notice--error" role="alert">{{ m }}</p> }
        <div class="form-row">
          <app-field label="Name" [control]="form.controls.name"><input class="control" formControlName="name" /></app-field>
          <app-field label="Email" [control]="form.controls.email"><input class="control" type="email" formControlName="email" autocomplete="off" /></app-field>
          <app-field label="Role" [hint]="self ? 'You cannot change your own role' : ''" [control]="form.controls.role">
            <select class="control" formControlName="role">@for (r of roleKeys; track r) { <option [value]="r">{{ roles[r] }}</option> }</select>
          </app-field>
          <app-field label="Job title" [optional]="true" [control]="form.controls.job_title"><input class="control" formControlName="job_title" /></app-field>
          <app-field label="Phone" [optional]="true" [control]="form.controls.phone"><input class="control" type="tel" formControlName="phone" /></app-field>
          @if (!user()) {
            <app-field label="First password" hint="Share it safely. It can be changed later" [control]="form.controls.password">
              <input class="control" type="password" formControlName="password" autocomplete="new-password" />
            </app-field>
          }
        </div>
        <div class="form-actions">
          <button type="button" class="btn" (click)="closed.emit()">Cancel</button>
          <button type="submit" class="btn btn--primary" [disabled]="busy()">{{ user() ? 'Save changes' : 'Add person' }}</button>
        </div>
      </form>
    </app-dialog>
  `,
})
export class PersonForm implements OnInit {
  private readonly api = inject(UsersApi);
  private readonly auth = inject(AuthStore);
  readonly user = input<User>();
  readonly saved = output<User>();
  readonly closed = output<void>();
  protected readonly roles = ROLE_LABELS;
  protected readonly roleKeys = TENANT_ROLES;
  protected readonly busy = signal(false);
  protected readonly error = signal<string | null>(null);
  protected self = false;
  protected readonly form = inject(NonNullableFormBuilder).group({
    name: ['', [required, Validators.maxLength(120)]],
    email: ['', [required, Validators.email]],
    role: ['team_member' as TenantRole],
    job_title: ['', Validators.maxLength(120)],
    phone: ['', phone],
    password: ['', [required, password]],
  });

  ngOnInit(): void {
    const u = this.user();
    if (u) {
      this.self = u.id === this.auth.user()?.id;
      this.form.patchValue({ ...u, role: u.role as TenantRole });
      this.form.controls.password.disable();
      if (this.self) {
        this.form.controls.role.disable();
      }
    }
  }
  protected save(): void {
    this.form.markAllAsTouched();
    if (this.form.invalid) {
      return;
    }
    const { password: first, ...details } = this.form.getRawValue();
    const u = this.user();
    this.busy.set(true);
    this.error.set(null);
    (u ? this.api.update(u.id, details) : this.api.create({ ...details, password: first })).pipe(finalize(() => this.busy.set(false))).subscribe({
      next: (saved) => this.saved.emit(saved),
      error: (e: unknown) => this.error.set(applyServerErrors(this.form, e)),
    });
  }
}

/** Sets a new password for someone who lost theirs. */
@Component({
  selector: 'app-password-form',
  imports: [...FORM_KIT, Dialog],
  template: `
    <app-dialog [heading]="'Set password of ' + user().name" (closed)="closed.emit()">
      <form class="form" [formGroup]="form" (ngSubmit)="save()">
        @if (error(); as m) { <p class="notice notice--error" role="alert">{{ m }}</p> }
        <app-field label="New password" hint="This signs them out on every device" [control]="form.controls.password">
          <input class="control" type="password" formControlName="password" autocomplete="new-password" />
        </app-field>
        <div class="form-actions">
          <button type="button" class="btn" (click)="closed.emit()">Cancel</button>
          <button type="submit" class="btn btn--primary" [disabled]="busy()">Set password</button>
        </div>
      </form>
    </app-dialog>
  `,
})
export class PasswordForm {
  private readonly api = inject(UsersApi);
  readonly user = input.required<User>();
  readonly saved = output<void>();
  readonly closed = output<void>();
  protected readonly busy = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly form = inject(NonNullableFormBuilder).group({ password: ['', [required, password]] });

  protected save(): void {
    this.form.markAllAsTouched();
    if (this.form.invalid) {
      return;
    }
    this.busy.set(true);
    this.api.resetPassword(this.user().id, this.form.getRawValue().password).pipe(finalize(() => this.busy.set(false))).subscribe({
      next: () => this.saved.emit(),
      error: (e: unknown) => this.error.set(applyServerErrors(this.form, e)),
    });
  }
}
