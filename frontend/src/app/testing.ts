import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { EnvironmentProviders, Provider } from '@angular/core';
import { provideRouter } from '@angular/router';

import { authInterceptor, errorInterceptor } from './core/auth/auth.interceptor';
import { LoginResponse, Permission, Project, Role, Task } from './core/models/models';

/** Providers and sample data for the specs. */
export const testProviders: (Provider | EnvironmentProviders)[] = [
  provideRouter([{ path: '**', children: [] }]),
  provideHttpClient(withInterceptors([errorInterceptor, authInterceptor])),
  provideHttpClientTesting(),
];

export function loginResponse(role: Role, permissions: Permission[] = []): LoginResponse {
  const platform = role === 'super_admin';
  return {
    token: 'token-1',
    expires_at: '2030-01-01T00:00:00Z',
    redirect: platform ? '/admin/dashboard' : '/app/dashboard',
    user: {
      id: 'u1', name: 'Asha Rao', email: 'asha@org.test', role, active: true, job_title: '', phone: '', last_login_at: null,
      created_at: '2026-01-01T00:00:00Z', permissions, organization: platform ? null : { id: 't1', name: 'Org', slug: 'org' },
    },
  };
}

export const sampleProject: Project = {
  id: 'p1', name: 'Metro', code: 'METRO', description: '', status: 'active', priority: 'high', start_date: '2026-01-01',
  end_date: '2026-12-31', manager: { id: 'u1', name: 'Asha Rao', role: 'project_manager', active: true }, members: [],
  member_count: 0, task_count: 4, done_count: 1, progress: 25, can_manage: true, created_at: '', updated_at: '',
};

export const sampleTask: Task = {
  id: 't1', title: 'Survey', description: '', status: 'todo', priority: 'low', due_date: null, overdue: false, completed_at: null,
  project: { id: 'p1', name: 'Metro', code: 'METRO' }, assignee: null, can_edit: false, can_delete: false, can_move: true,
  created_at: '', updated_at: '',
};
