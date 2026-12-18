import { DatePipe } from '@angular/common';
import { Component, inject } from '@angular/core';

import { ActivityApi, PlatformApi } from '../../core/api/services';
import { AuthStore } from '../../core/auth/auth.store';
import { AuditEntry } from '../../core/models/models';
import { ListStore } from '../../core/ui/list-store';
import { Cell, Column, DataTable } from '../../shared/data-table';

/** Audit log. Super admins see platform events, everyone else events of their organization. */
@Component({
  selector: 'app-activity',
  imports: [DatePipe, DataTable, Cell],
  template: `
    <header class="page-head"><div><h1>Activity history</h1><p>{{ intro }}</p></div></header>
    <div class="filters">
      <input class="control" type="search" placeholder="Search events or people" aria-label="Search activity" [value]="list.filters()['search'] ?? ''" (input)="list.filter('search', $any($event.target).value)" />
      <select class="control" aria-label="Subject" [value]="list.filters()['entity_type'] ?? ''" (change)="list.filter('entity_type', $any($event.target).value)">
        <option value="">All subjects</option>@for (s of subjects; track s.key) { <option [value]="s.key">{{ s.label }}</option> }
      </select>
      <input class="control" type="date" aria-label="From date" [value]="list.filters()['from'] ?? ''" (change)="list.filter('from', $any($event.target).value)" />
      <input class="control" type="date" aria-label="To date" [value]="list.filters()['to'] ?? ''" (change)="list.filter('to', $any($event.target).value)" />
    </div>
    <section class="panel">
      <app-table [store]="list" [columns]="columns" caption="Activity">
        <ng-template appCell="what" [appCellOf]="list.items()" let-e>{{ e.summary }}</ng-template>
        <ng-template appCell="who" [appCellOf]="list.items()" let-e>{{ e.actor_name }}</ng-template>
        <ng-template appCell="ip" [appCellOf]="list.items()" let-e><span class="muted">{{ e.ip }}</span></ng-template>
        <ng-template appCell="when" [appCellOf]="list.items()" let-e>{{ e.created_at | date: 'd MMM y, HH:mm:ss' }}</ng-template>
      </app-table>
    </section>
  `,
})
export class Activity {
  private readonly auth = inject(AuthStore);
  private readonly activity = inject(ActivityApi);
  private readonly platformApi = inject(PlatformApi);
  private readonly platform = this.auth.hasRole('super_admin');
  private readonly admin = this.platform || this.auth.hasRole('org_admin');

  protected readonly intro = this.platform
    ? 'What platform admins did. Activity inside organizations is visible only to them.'
    : this.admin ? 'Who changed what in your organization.' : 'Who changed what in your projects.';
  protected readonly list = new ListStore<AuditEntry>((q) => (this.platform ? this.platformApi.auditLogs(q) : this.activity.auditLogs(q)), {
    sort: { key: 'created_at', order: 'desc' },
  });
  protected readonly subjects = (
    this.platform
      ? [['tenant', 'Organizations'], ['settings', 'Settings'], ['user', 'Sign-ins and accounts']]
      : [['project', 'Projects'], ['task', 'Tasks'], ['comment', 'Comments'], ['attachment', 'Files'], ['user', 'People'], ['organization', 'Organization']]
  ).map(([key, label]) => ({ key, label }));
  protected readonly columns: Column[] = [
    { key: 'what', label: 'Event' },
    { key: 'who', label: 'Person' },
    ...(this.admin ? [{ key: 'ip', label: 'Address' }] : []),
    { key: 'when', label: 'Time', sort: 'created_at' },
  ];
}
