import { Routes } from '@angular/router';

import { Shell } from '../../layout/shell';

export const ADMIN_ROUTES: Routes = [
  {
    path: '',
    component: Shell,
    children: [
      { path: '', pathMatch: 'full', redirectTo: 'dashboard' },
      { path: 'dashboard', title: 'Platform dashboard', loadComponent: () => import('./admin-dashboard').then((m) => m.AdminDashboard) },
      { path: 'tenants', title: 'Organizations', loadComponent: () => import('./tenants').then((m) => m.Tenants) },
      { path: 'tenants/:id', title: 'Organization', loadComponent: () => import('./tenant-detail').then((m) => m.TenantDetail) },
      { path: 'activity', title: 'Platform activity', loadComponent: () => import('../activity/activity').then((m) => m.Activity) },
      { path: 'settings', title: 'Platform settings', loadComponent: () => import('./settings').then((m) => m.PlatformSettings) },
      { path: 'profile', title: 'Your profile', loadComponent: () => import('../account/profile').then((m) => m.Profile) },
    ],
  },
];
