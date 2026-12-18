import { Routes } from '@angular/router';

import { permissionGuard, roleGuard } from '../core/auth/guards';
import { Shell } from '../layout/shell';

export const TENANT_ROUTES: Routes = [
  {
    path: '',
    component: Shell,
    children: [
      { path: '', pathMatch: 'full', redirectTo: 'dashboard' },
      { path: 'dashboard', title: 'Dashboard', loadComponent: () => import('./dashboard/dashboard').then((m) => m.DashboardPage) },
      { path: 'projects', title: 'Projects', loadComponent: () => import('./projects/projects').then((m) => m.Projects) },
      { path: 'projects/:id', title: 'Project', loadComponent: () => import('./projects/project-detail').then((m) => m.ProjectDetail) },
      {
        path: 'tasks',
        title: 'All tasks',
        canActivate: [permissionGuard('task.view_all')],
        data: { mine: false },
        loadComponent: () => import('./tasks/tasks').then((m) => m.Tasks),
      },
      { path: 'my-tasks', title: 'My tasks', data: { mine: true }, loadComponent: () => import('./tasks/tasks').then((m) => m.Tasks) },
      { path: 'tasks/:id', title: 'Task', loadComponent: () => import('./tasks/task-detail').then((m) => m.TaskDetail) },
      {
        path: 'people',
        title: 'People',
        canActivate: [roleGuard('org_admin', 'project_manager')],
        loadComponent: () => import('./people/people').then((m) => m.People),
      },
      {
        path: 'organization',
        title: 'Organization',
        canActivate: [roleGuard('org_admin')],
        loadComponent: () => import('./organization/organization').then((m) => m.OrganizationPage),
      },
      {
        path: 'activity',
        title: 'Activity history',
        canActivate: [permissionGuard('audit.view')],
        loadComponent: () => import('./activity/activity').then((m) => m.Activity),
      },
      { path: 'notifications', title: 'Notifications', loadComponent: () => import('./activity/notifications').then((m) => m.Notifications) },
      { path: 'profile', title: 'Your profile', loadComponent: () => import('./account/profile').then((m) => m.Profile) },
    ],
  },
];
