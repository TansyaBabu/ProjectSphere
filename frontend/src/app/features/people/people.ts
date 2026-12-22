import { DatePipe } from '@angular/common';
import { Component, inject, signal } from '@angular/core';

import { toApiError } from '../../core/api/errors';
import { UsersApi } from '../../core/api/services';
import { AuthStore } from '../../core/auth/auth.store';
import { ROLE_LABELS, TENANT_ROLES } from '../../core/models/labels';
import { User } from '../../core/models/models';
import { ConfirmService } from '../../core/ui/confirm.service';
import { ListStore } from '../../core/ui/list-store';
import { ToastService } from '../../core/ui/toast.service';
import { Avatar } from '../../shared/avatar';
import { Badge } from '../../shared/badge';
import { Cell, Column, DataTable } from '../../shared/data-table';
import { PasswordForm, PersonForm } from './person-form';

@Component({
  selector: 'app-people',
  imports: [DatePipe, Avatar, DataTable, Cell, Badge, PersonForm, PasswordForm],
  templateUrl: './people.html',
  styles: `.person { display: flex; align-items: center; gap: 12px; } .person .muted { font-size: 13.5px; }`,
})
export class People {
  private readonly api = inject(UsersApi);
  private readonly toast = inject(ToastService);
  private readonly confirm = inject(ConfirmService);
  protected readonly auth = inject(AuthStore);
  protected readonly roles = ROLE_LABELS;
  protected readonly roleKeys = TENANT_ROLES;
  protected readonly admin = this.auth.hasRole('org_admin');
  protected readonly list = new ListStore<User>((q) => this.api.list(q), { sort: { key: 'name', order: 'asc' } });
  protected readonly dialog = signal<{ kind: 'person' | 'password'; user?: User } | null>(null);
  protected readonly columns: Column[] = [
    { key: 'name', label: 'Name', sort: 'name' },
    { key: 'role', label: 'Role', sort: 'role' },
    { key: 'status', label: 'Status' },
    { key: 'login', label: 'Last sign-in', sort: 'last_login_at' },
    ...(this.admin ? [{ key: 'actions', label: 'Actions', end: true }] : []),
  ];

  protected saved(text: string): void {
    this.dialog.set(null);
    this.toast.success(text);
    this.list.refresh();
  }
  protected async toggle(u: User): Promise<void> {
    if (u.active && !(await this.confirm.ask({ title: `Deactivate ${u.name}?`, message: 'They are signed out at once and cannot sign in until you activate them again. Their work stays.', action: 'Deactivate', danger: true }))) {
      return;
    }
    this.api.setActive(u.id, !u.active).subscribe({
      next: () => this.saved(u.active ? `${u.name} is deactivated` : `${u.name} is active`),
      error: (e: unknown) => this.toast.error(toApiError(e).message),
    });
  }
}