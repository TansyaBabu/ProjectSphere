import { Component, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';

import { toApiError } from '../../core/api/errors';
import { PlatformApi } from '../../core/api/services';
import { PlatformDashboard, Tenant } from '../../core/models/models';
import { ListStore } from '../../core/ui/list-store';
import { ActivityList } from '../../shared/activity-list';
import { StateView } from '../../shared/state-view';
import { TenantsTable } from './tenants-table';

@Component({
  selector: 'app-admin-dashboard',
  imports: [RouterLink, ActivityList, StateView, TenantsTable],
  template: `
    <header class="page-head">
      <div><h1>Platform dashboard</h1><p>Organizations on the platform and recent platform activity.</p></div>
      <a class="btn btn--primary" routerLink="/admin/tenants" [queryParams]="{ new: 1 }">Register organization</a>
    </header>
    @if (data(); as d) {
      <dl class="figures">
        <div class="main"><dt>Registered organizations</dt><dd>{{ d.tenants }}</dd></div>
        <div><dt>Active</dt><dd>{{ d.active_tenants }}</dd></div>
        <div><dt>Inactive</dt><dd>{{ d.inactive_tenants }}</dd></div>
        <div><dt>Users</dt><dd>{{ d.users }}</dd></div>
        <div><dt>Projects</dt><dd>{{ d.projects }}</dd></div>
        <div><dt>Tasks</dt><dd>{{ d.tasks }}</dd></div>
      </dl>
      <section class="panel">
        <div class="panel-head"><h2>Organizations</h2><a routerLink="/admin/tenants">Manage organizations</a></div>
        <app-tenants-table [list]="tenants" />
      </section>
      <section class="panel">
        <div class="panel-head"><h2>Platform activity</h2><a routerLink="/admin/activity">View all activity</a></div>
        <app-activity-list [entries]="d.recent_activity" />
      </section>
    } @else {
      <app-state [kind]="error() ? 'error' : 'loading'" [text]="error() ?? ''" (retry)="load()" />
    }
  `,
  styleUrl: '../dashboard/dashboard.scss',
})
export class AdminDashboard {
  private readonly api = inject(PlatformApi);
  protected readonly tenants = new ListStore<Tenant>((q) => this.api.tenants(q));
  protected readonly data = signal<PlatformDashboard | null>(null);
  protected readonly error = signal<string | null>(null);

  constructor() {
    this.load();
  }
  protected load(): void {
    this.error.set(null);
    this.api.dashboard().subscribe({ next: (d) => this.data.set(d), error: (e: unknown) => this.error.set(toApiError(e).message) });
  }
}
