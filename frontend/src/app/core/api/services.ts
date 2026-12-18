import { Injectable, inject, signal } from '@angular/core';
import { Observable, tap } from 'rxjs';

import {
  AppNotification, Attachment, AuditEntry, CreateTenantInput, Dashboard, Page, PermissionMatrix, PlatformDashboard, Project,
  ProjectInput, PublicSettings, RoleMatrix, Settings, SupportAccess, SupportView, Task, TaskComment, TaskInput, TaskStatus,
  Tenant, TenantInput, User, UserInput,
} from '../models/models';
import { ApiService, Query } from './api.service';

@Injectable({ providedIn: 'root' })
export class PlatformApi {
  private readonly api = inject(ApiService);

  publicSettings = () => this.api.get<PublicSettings>('/settings/public');
  dashboard = () => this.api.get<PlatformDashboard>('/admin/dashboard');
  tenants = (q: Query) => this.api.get<Page<Tenant>>('/admin/tenants', q);
  tenant = (id: string) => this.api.get<Tenant>(`/admin/tenants/${id}`);
  createTenant = (body: CreateTenantInput) => this.api.post<Tenant>('/admin/tenants', body);
  updateTenant = (id: string, body: TenantInput) => this.api.put<Tenant>(`/admin/tenants/${id}`, body);
  setTenantStatus = (id: string, active: boolean) => this.api.patch<Tenant>(`/admin/tenants/${id}/status`, { active });
  supportView = (id: string) => this.api.get<SupportView>(`/admin/tenants/${id}/support-view`);
  settings = () => this.api.get<Settings>('/admin/settings');
  updateSettings = (body: Settings) => this.api.put<Settings>('/admin/settings', body);
  auditLogs = (q: Query) => this.api.get<Page<AuditEntry>>('/admin/audit-logs', q);
}

@Injectable({ providedIn: 'root' })
export class OrganizationApi {
  private readonly api = inject(ApiService);

  get = () => this.api.get<Tenant>('/organization');
  update = (body: TenantInput) => this.api.put<Tenant>('/organization', body);
  permissions = () => this.api.get<PermissionMatrix>('/organization/permissions');
  updatePermissions = (roles: RoleMatrix) => this.api.put<PermissionMatrix>('/organization/permissions', { roles });
  supportAccess = () => this.api.get<SupportAccess>('/organization/support-access');
  grantSupport = (reason: string, hours: number) =>
    this.api.post<SupportAccess>('/organization/support-access', { reason, hours });
  revokeSupport = () => this.api.delete('/organization/support-access');
}

@Injectable({ providedIn: 'root' })
export class UsersApi {
  private readonly api = inject(ApiService);

  list = (q: Query) => this.api.get<Page<User>>('/users', q);
  create = (body: UserInput) => this.api.post<User>('/users', body);
  update = (id: string, body: UserInput) => this.api.put<User>(`/users/${id}`, body);
  setActive = (id: string, active: boolean) => this.api.patch<User>(`/users/${id}/status`, { active });
  resetPassword = (id: string, password: string) => this.api.post<void>(`/users/${id}/reset-password`, { password });
}

@Injectable({ providedIn: 'root' })
export class ProjectsApi {
  private readonly api = inject(ApiService);

  list = (q: Query) => this.api.get<Page<Project>>('/projects', q);
  get = (id: string) => this.api.get<Project>(`/projects/${id}`);
  create = (body: ProjectInput) => this.api.post<Project>('/projects', body);
  update = (id: string, body: ProjectInput) => this.api.put<Project>(`/projects/${id}`, body);
  remove = (id: string) => this.api.delete(`/projects/${id}`);
  addMember = (id: string, userId: string) => this.api.post<Project>(`/projects/${id}/members`, { user_id: userId });
  removeMember = (id: string, userId: string) => this.api.delete(`/projects/${id}/members/${userId}`);
}

@Injectable({ providedIn: 'root' })
export class TasksApi {
  private readonly api = inject(ApiService);

  list = (q: Query) => this.api.get<Page<Task>>('/tasks', q);
  get = (id: string) => this.api.get<Task>(`/tasks/${id}`);
  create = (projectId: string, body: TaskInput) => this.api.post<Task>('/tasks', { project_id: projectId, ...body });
  update = (id: string, body: TaskInput) => this.api.put<Task>(`/tasks/${id}`, body);
  setStatus = (id: string, status: TaskStatus) => this.api.patch<Task>(`/tasks/${id}/status`, { status });
  remove = (id: string) => this.api.delete(`/tasks/${id}`);
  comments = (id: string, page: number) =>
    this.api.get<Page<TaskComment>>(`/tasks/${id}/comments`, { page, page_size: 50 });
  addComment = (id: string, body: string) => this.api.post<TaskComment>(`/tasks/${id}/comments`, { body });
  removeComment = (id: string) => this.api.delete(`/comments/${id}`);
  attachments = (id: string) => this.api.get<Attachment[]>(`/tasks/${id}/attachments`);
  removeAttachment = (id: string) => this.api.delete(`/attachments/${id}`);
  download = (id: string) => this.api.blob(`/attachments/${id}/download`);
  upload = (id: string, file: File) => {
    const form = new FormData();
    form.append('file', file);
    return this.api.post<Attachment>(`/tasks/${id}/attachments`, form);
  };
}

@Injectable({ providedIn: 'root' })
export class ActivityApi {
  private readonly api = inject(ApiService);

  dashboard = () => this.api.get<Dashboard>('/dashboard');
  auditLogs = (q: Query) => this.api.get<Page<AuditEntry>>('/audit-logs', q);
}

/** Notifications keep the unread number in a signal, so the header badge follows every change. */
@Injectable({ providedIn: 'root' })
export class NotificationsApi {
  private readonly api = inject(ApiService);
  private readonly count = signal(0);
  readonly unread = this.count.asReadonly();

  list = (q: Query) => this.api.get<Page<AppNotification>>('/notifications', q);
  refresh(): Observable<{ unread: number }> {
    return this.api.get<{ unread: number }>('/notifications/unread-count').pipe(tap((r) => this.count.set(r.unread)));
  }
  markRead(id: string): Observable<void> {
    return this.api.patch<void>(`/notifications/${id}/read`).pipe(tap(() => this.count.update((n) => Math.max(0, n - 1))));
  }
  markAllRead(): Observable<void> {
    return this.api.post<void>('/notifications/read-all').pipe(tap(() => this.count.set(0)));
  }
  reset(): void {
    this.count.set(0);
  }
}
