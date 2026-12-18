import { DatePipe } from '@angular/common';
import { Component, input } from '@angular/core';
import { RouterLink } from '@angular/router';

import { Tenant } from '../../core/models/models';
import { ListStore } from '../../core/ui/list-store';
import { Badge } from '../../shared/badge';
import { Cell, Column, DataTable } from '../../shared/data-table';

/** The organization list, used on the dashboard and on the organizations page. */
@Component({
  selector: 'app-tenants-table',
  imports: [RouterLink, DatePipe, DataTable, Cell, Badge],
  template: `
    <app-table [store]="list()" [columns]="columns" caption="Organizations" emptyTitle="No organizations yet"
      emptyText="Register the first one to get started.">
      <ng-template appCell="name" [appCellOf]="list().items()" let-t>
        <a class="strong-link" [routerLink]="['/admin/tenants', t.id]">{{ t.name }}</a><div class="muted">{{ t.slug }}</div>
      </ng-template>
      <ng-template appCell="contact" [appCellOf]="list().items()" let-t>
        {{ t.contact_name }}<div class="muted">{{ t.contact_email }}@if (t.contact_phone) {<br />{{ t.contact_phone }}}</div>
      </ng-template>
      <ng-template appCell="users" [appCellOf]="list().items()" let-t>{{ t.user_count }}</ng-template>
      <ng-template appCell="status" [appCellOf]="list().items()" let-t><app-badge [value]="t.status" /></ng-template>
      <ng-template appCell="created" [appCellOf]="list().items()" let-t>{{ t.created_at | date: 'd MMM y' }}</ng-template>
    </app-table>
  `,
})
export class TenantsTable {
  readonly list = input.required<ListStore<Tenant>>();
  protected readonly columns: Column[] = [
    { key: 'name', label: 'Organization', sort: 'name' },
    { key: 'contact', label: 'Contact' },
    { key: 'users', label: 'Users', end: true },
    { key: 'status', label: 'Status', sort: 'status' },
    { key: 'created', label: 'Registered', sort: 'created_at' },
  ];
}
