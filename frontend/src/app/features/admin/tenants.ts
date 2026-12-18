import { Component, OnInit, inject, input, signal } from '@angular/core';
import { NonNullableFormBuilder, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { finalize } from 'rxjs';

import { applyServerErrors } from '../../core/api/errors';
import { PlatformApi } from '../../core/api/services';
import { Tenant } from '../../core/models/models';
import { ListStore } from '../../core/ui/list-store';
import { ToastService } from '../../core/ui/toast.service';
import { password, required } from '../../core/ui/validators';
import { Dialog } from '../../shared/dialog';
import { FORM_KIT } from '../../shared/form-kit';
import { TenantFields, tenantForm } from './tenant-fields';
import { TenantsTable } from './tenants-table';

@Component({
  selector: 'app-tenants',
  imports: [...FORM_KIT, Dialog, TenantFields, TenantsTable],
  templateUrl: './tenants.html',
})
export class Tenants implements OnInit {
  private readonly api = inject(PlatformApi);
  private readonly toast = inject(ToastService);
  private readonly router = inject(Router);
  private readonly fb = inject(NonNullableFormBuilder);
  protected readonly list = new ListStore<Tenant>((q) => this.api.tenants(q));

  /** Query parameter ?new=1 opens the form directly. */
  readonly new = input<string>();
  protected readonly open = signal(false);
  protected readonly busy = signal(false);
  protected readonly error = signal<string | null>(null);
  protected details = tenantForm(this.fb);
  protected admin = this.adminForm();

  ngOnInit(): void {
    if (this.new()) {
      this.show();
    }
  }

  protected show(): void {
    this.details = tenantForm(this.fb);
    this.admin = this.adminForm();
    this.error.set(null);
    this.open.set(true);
  }
  protected close(): void {
    this.open.set(false);
    if (this.new()) {
      void this.router.navigate([], { queryParams: {} });
    }
  }

  protected save(): void {
    this.details.markAllAsTouched();
    this.admin.markAllAsTouched();
    if (this.details.invalid || this.admin.invalid) {
      return;
    }
    this.busy.set(true);
    this.error.set(null);
    this.api
      .createTenant({ ...this.details.getRawValue(), ...this.admin.getRawValue() })
      .pipe(finalize(() => this.busy.set(false)))
      .subscribe({
        next: (t) => {
          this.toast.success(`${t.name} is registered`);
          this.list.refresh();
          this.close();
        },
        error: (err: unknown) => {
          const a = applyServerErrors(this.details, err);
          const b = applyServerErrors(this.admin, err);
          this.error.set(a && b); // each form leaves the other one's fields unplaced
        },
      });
  }

  private adminForm() {
    return this.fb.group({
      slug: ['', Validators.pattern(/^[a-z0-9]+(-[a-z0-9]+)*$/)],
      admin_name: ['', required],
      admin_email: ['', [required, Validators.email]],
      admin_password: ['', [required, password]],
    });
  }
}
