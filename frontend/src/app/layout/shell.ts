import { Component, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { EMPTY, catchError, filter, switchMap, timer } from 'rxjs';

import { NotificationsApi } from '../core/api/services';
import { AuthStore } from '../core/auth/auth.store';
import { ROLE_LABELS } from '../core/models/labels';
import { Avatar } from '../shared/avatar';
import { Icon } from '../shared/icon';

interface NavItem {
  label: string;
  path: string;
  icon: string;
}

/** Frame of both areas: navigation by role, notifications and account. */
@Component({
  selector: 'app-shell',
  imports: [RouterOutlet, RouterLink, RouterLinkActive, Avatar, Icon],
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
        { label: 'Dashboard', path: '/admin/dashboard', icon: 'dashboard' },
        { label: 'Organizations', path: '/admin/tenants', icon: 'tenants' },
        { label: 'Activity', path: '/admin/activity', icon: 'activity' },
        { label: 'Settings', path: '/admin/settings', icon: 'settings' },
      ];
    }
    const items: (NavItem | false)[] = [
      { label: 'Dashboard', path: '/app/dashboard', icon: 'dashboard' },
      { label: 'Projects', path: '/app/projects', icon: 'projects' },
      { label: 'My tasks', path: '/app/my-tasks', icon: 'mine' },
      auth.can('task.view_all') && { label: 'All tasks', path: '/app/tasks', icon: 'tasks' },
      auth.hasRole('org_admin', 'project_manager') && { label: 'People', path: '/app/people', icon: 'people' },
      auth.can('audit.view') && { label: 'Activity', path: '/app/activity', icon: 'activity' },
      auth.hasRole('org_admin') && { label: 'Organization', path: '/app/organization', icon: 'organization' },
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