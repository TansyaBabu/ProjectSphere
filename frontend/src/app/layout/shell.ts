import { Component, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { EMPTY, catchError, filter, switchMap, timer } from 'rxjs';

import { NotificationsApi } from '../core/api/services';
import { AuthStore } from '../core/auth/auth.store';
import { ROLE_LABELS } from '../core/models/labels';

interface NavItem {
  label: string;
  path: string;
}

/** Frame of both areas: navigation by role, notifications and account. */
@Component({
  selector: 'app-shell',
  imports: [RouterOutlet, RouterLink, RouterLinkActive],
  templateUrl: './shell.html',
  styleUrl: './shell.scss',
})
export class Shell {
  protected readonly auth = inject(AuthStore);
  protected readonly notifications = inject(NotificationsApi);
  protected readonly menuOpen = signal(false);
  protected readonly roles = ROLE_LABELS;

  protected readonly base = computed(() => (this.auth.hasRole('super_admin') ? '/admin' : '/app'));
  protected readonly workspace = computed(() => this.auth.user()?.organization?.name ?? 'Platform administration');
  protected readonly nav = computed<NavItem[]>(() => {
    const auth = this.auth;
    if (auth.hasRole('super_admin')) {
      return [
        { label: 'Dashboard', path: '/admin/dashboard' },
        { label: 'Organizations', path: '/admin/tenants' },
        { label: 'Activity', path: '/admin/activity' },
        { label: 'Settings', path: '/admin/settings' },
      ];
    }
    const items: (NavItem | false)[] = [
      { label: 'Dashboard', path: '/app/dashboard' },
      { label: 'Projects', path: '/app/projects' },
      { label: 'My tasks', path: '/app/my-tasks' },
      auth.can('task.view_all') && { label: 'All tasks', path: '/app/tasks' },
      auth.hasRole('org_admin', 'project_manager') && { label: 'People', path: '/app/people' },
      auth.can('audit.view') && { label: 'Activity', path: '/app/activity' },
      auth.hasRole('org_admin') && { label: 'Organization', path: '/app/organization' },
    ];
    return items.filter((i): i is NavItem => !!i);
  });

  constructor() {
    inject(Router).events.pipe(filter((e) => e instanceof NavigationEnd), takeUntilDestroyed()).subscribe(() => this.menuOpen.set(false));
    if (!this.auth.hasRole('super_admin')) {
      timer(0, 30_000)
        .pipe(switchMap(() => this.notifications.refresh().pipe(catchError(() => EMPTY))), takeUntilDestroyed())
        .subscribe();
    }
  }
}
