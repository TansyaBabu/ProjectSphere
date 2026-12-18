import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import { NonNullableFormBuilder } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { finalize } from 'rxjs';

import { applyServerErrors, toApiError } from '../../core/api/errors';
import { PlatformApi } from '../../core/api/services';
import { ROLE_LABELS } from '../../core/models/labels';
import { SupportView, Tenant } from '../../core/models/models';
import { ConfirmService } from '../../core/ui/confirm.service';
import { ToastService } from '../../core/ui/toast.service';
import { Badge } from '../../shared/badge';
import { StateView } from '../../shared/state-view';
import { StatusStrip } from '../../shared/status-strip';
import { TenantFields, TenantForm, tenantForm } from './tenant-fields';

@Component({
  selector: 'app-tenant-detail',
  imports: [RouterLink, DatePipe, Badge, StateView, StatusStrip, TenantFields],
  templateUrl: './tenant-detail.html',
  styles: `
    section { margin-bottom: 20px; }
    .form-actions { margin-top: 16px; }
    .support { display: grid; gap: 20px; }
    .rows li { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 4px 16px; padding: 8px 0; border-bottom: 1px solid var(--line); }
    h3 { margin-bottom: 8px; }
  `,
})
export class TenantDetail implements OnInit {
  private readonly api = inject(PlatformApi);
  private readonly toast = inject(ToastService);
  private readonly confirm = inject(ConfirmService);
  private readonly fb = inject(NonNullableFormBuilder);
  readonly id = input.required<string>();

  protected readonly tenant = signal<Tenant | null>(null);
  protected readonly error = signal<string | null>(null);
  protected readonly formError = signal<string | null>(null);
  protected readonly busy = signal(false);
  protected readonly support = signal<SupportView | null>(null);
  protected readonly roles = ROLE_LABELS;
  protected form!: TenantForm;

  ngOnInit(): void {
    this.load();
  }
  protected load(): void {
    this.error.set(null);
    this.api.tenant(this.id()).subscribe({
      next: (t) => {
        this.form = tenantForm(this.fb, t);
        this.tenant.set(t);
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
    this.api.updateTenant(this.id(), this.form.getRawValue()).pipe(finalize(() => this.busy.set(false))).subscribe({
      next: (t) => {
        this.tenant.set(t);
        this.toast.success('Organization saved');
      },
      error: (e: unknown) => this.formError.set(applyServerErrors(this.form, e)),
    });
  }

  protected async toggle(t: Tenant): Promise<void> {
    const activate = t.status === 'inactive';
    if (!activate && !(await this.confirm.ask({
      title: `Deactivate ${t.name}?`,
      message: 'All of its users are signed out and cannot sign in until you activate it again. No data is deleted.',
      action: 'Deactivate organization', danger: true,
    }))) {
      return;
    }
    this.api.setTenantStatus(t.id, activate).subscribe({
      next: (next) => {
        this.tenant.set(next);
        this.toast.success(activate ? `${t.name} is active` : `${t.name} is deactivated`);
      },
      error: (e: unknown) => this.toast.error(toApiError(e).message),
    });
  }

  protected openSupport(): void {
    this.api.supportView(this.id()).subscribe({
      next: (v) => this.support.set(v),
      error: (e: unknown) => {
        this.toast.error(toApiError(e).message);
        this.load(); // the authorization may have ended in the meantime
      },
    });
  }
}
