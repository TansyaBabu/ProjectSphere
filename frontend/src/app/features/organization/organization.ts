import { DatePipe } from '@angular/common';
import { Component, inject, signal } from '@angular/core';
import { NonNullableFormBuilder, Validators } from '@angular/forms';
import { finalize, forkJoin } from 'rxjs';

import { applyServerErrors, toApiError } from '../../core/api/errors';
import { OrganizationApi } from '../../core/api/services';
import { AuthStore } from '../../core/auth/auth.store';
import { ConfigurableRole, PermissionMatrix, RoleMatrix, SupportAccess } from '../../core/models/models';
import { ToastService } from '../../core/ui/toast.service';
import { required } from '../../core/ui/validators';
import { FORM_KIT } from '../../shared/form-kit';
import { StateView } from '../../shared/state-view';
import { TenantFields, TenantForm, tenantForm } from '../admin/tenant-fields';

@Component({
  selector: 'app-organization',
  imports: [...FORM_KIT, DatePipe, StateView, TenantFields],
  templateUrl: './organization.html',
  styleUrl: './organization.scss',
})
export class OrganizationPage {
  private readonly api = inject(OrganizationApi);
  private readonly auth = inject(AuthStore);
  private readonly toast = inject(ToastService);
  private readonly fb = inject(NonNullableFormBuilder);

  protected readonly ready = signal(false);
  protected readonly busy = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly formError = signal<string | null>(null);
  protected readonly supportError = signal<string | null>(null);
  protected readonly catalogue = signal<PermissionMatrix['catalogue']>([]);
  protected readonly matrix = signal<RoleMatrix>({ project_manager: {}, team_member: {} });
  protected readonly support = signal<SupportAccess>({ active: false });
  protected readonly columns: { role: ConfigurableRole; label: string }[] = [
    { role: 'project_manager', label: 'Project manager' },
    { role: 'team_member', label: 'Team member' },
  ];
  protected form!: TenantForm;
  protected readonly supportForm = this.fb.group({
    reason: ['', [required, Validators.minLength(5), Validators.maxLength(300)]],
    hours: [4, [Validators.required, Validators.min(1), Validators.max(72)]],
  });

  constructor() {
    this.load();
  }
  protected load(): void {
    this.error.set(null);
    forkJoin({ org: this.api.get(), permissions: this.api.permissions(), support: this.api.supportAccess() }).subscribe({
      next: ({ org, permissions, support }) => {
        this.form = tenantForm(this.fb, org);
        this.catalogue.set(permissions.catalogue);
        this.matrix.set(permissions.roles);
        this.support.set(support);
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
    this.formError.set(null);
    this.api.update(this.form.getRawValue()).pipe(finalize(() => this.busy.set(false))).subscribe({
      next: () => {
        this.toast.success('Organization saved');
        this.auth.reload().subscribe(); // the header shows the name
      },
      error: (e: unknown) => this.formError.set(applyServerErrors(this.form, e)),
    });
  }

  protected set(role: ConfigurableRole, key: string, allowed: boolean): void {
    this.matrix.update((m) => ({ ...m, [role]: { ...m[role], [key]: allowed } }));
  }
  protected savePermissions(): void {
    this.busy.set(true);
    this.api.updatePermissions(this.matrix()).pipe(finalize(() => this.busy.set(false))).subscribe({
      next: (p) => {
        this.matrix.set(p.roles);
        this.toast.success('Permissions saved');
      },
      error: (e: unknown) => this.toast.error(toApiError(e).message),
    });
  }

  protected grant(): void {
    this.supportForm.markAllAsTouched();
    if (this.supportForm.invalid) {
      return;
    }
    const { reason, hours } = this.supportForm.getRawValue();
    this.supportError.set(null);
    this.api.grantSupport(reason, hours).subscribe({
      next: (s) => {
        this.support.set(s);
        this.supportForm.reset();
        this.toast.success('Support access authorized');
      },
      error: (e: unknown) => this.supportError.set(applyServerErrors(this.supportForm, e)),
    });
  }
  protected revoke(): void {
    this.api.revokeSupport().subscribe({
      next: () => {
        this.support.set({ active: false });
        this.toast.success('Support access ended');
      },
      error: (e: unknown) => this.toast.error(toApiError(e).message),
    });
  }
}
