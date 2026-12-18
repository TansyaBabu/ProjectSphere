import { Routes } from '@angular/router';

import { guestGuard, homeRedirect, roleGuard } from './core/auth/guards';

export const routes: Routes = [
  { path: '', pathMatch: 'full', redirectTo: homeRedirect },
  {
    path: 'login',
    title: 'Sign in',
    canActivate: [guestGuard],
    loadComponent: () => import('./features/auth/login').then((m) => m.Login),
  },
  {
    path: 'admin',
    canActivate: [roleGuard('super_admin')],
    loadChildren: () => import('./features/admin/admin.routes').then((m) => m.ADMIN_ROUTES),
  },
  {
    path: 'app',
    canActivate: [roleGuard('org_admin', 'project_manager', 'team_member')],
    loadChildren: () => import('./features/tenant.routes').then((m) => m.TENANT_ROUTES),
  },
  { path: '**', title: 'Page not found', loadComponent: () => import('./features/not-found').then((m) => m.NotFound) },
];
