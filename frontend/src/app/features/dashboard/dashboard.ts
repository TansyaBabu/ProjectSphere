import { DatePipe } from '@angular/common';
import { Component, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';

import { toApiError } from '../../core/api/errors';
import { ActivityApi } from '../../core/api/services';
import { AuthStore } from '../../core/auth/auth.store';
import { PROJECT_STATUSES, PROJECT_STATUS_LABELS } from '../../core/models/labels';
import { Dashboard } from '../../core/models/models';
import { ActivityList } from '../../shared/activity-list';
import { ProjectTrack } from '../../shared/project-track';
import { StateView } from '../../shared/state-view';
import { StatusStrip } from '../../shared/status-strip';

@Component({
  selector: 'app-dashboard',
  imports: [RouterLink, DatePipe, ActivityList, ProjectTrack, StateView, StatusStrip],
  templateUrl: './dashboard.html',
  styleUrl: './dashboard.scss',
})
export class DashboardPage {
  private readonly api = inject(ActivityApi);
  protected readonly auth = inject(AuthStore);
  protected readonly data = signal<Dashboard | null>(null);
  protected readonly error = signal<string | null>(null);
  protected readonly today = new Date();
  protected readonly projectCounts = computed(() =>
    PROJECT_STATUSES.map((s) => ({ label: PROJECT_STATUS_LABELS[s], count: this.data()?.projects_by_status[s] ?? 0 })).filter((s) => s.count),
  );
  /** Members without the right to see all tasks get numbers about their own work. */
  protected readonly own = computed(() => !this.auth.can('task.view_all'));

  constructor() {
    this.load();
  }
  protected load(): void {
    this.error.set(null);
    this.api.dashboard().subscribe({ next: (d) => this.data.set(d), error: (e: unknown) => this.error.set(toApiError(e).message) });
  }
}
