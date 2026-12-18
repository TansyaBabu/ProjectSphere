import { Priority, ProjectStatus, Role, TaskStatus, TenantRole } from './models';

export const ROLE_LABELS: Record<Role, string> = {
  super_admin: 'Platform admin',
  org_admin: 'Organization admin',
  project_manager: 'Project manager',
  team_member: 'Team member',
};
export const TENANT_ROLES: TenantRole[] = ['org_admin', 'project_manager', 'team_member'];

export const PROJECT_STATUS_LABELS: Record<ProjectStatus, string> = {
  planning: 'Planning',
  active: 'Active',
  on_hold: 'On hold',
  completed: 'Completed',
  cancelled: 'Cancelled',
};
export const PROJECT_STATUSES = Object.keys(PROJECT_STATUS_LABELS) as ProjectStatus[];

export const TASK_STATUS_LABELS: Record<TaskStatus, string> = {
  todo: 'To do',
  in_progress: 'In progress',
  in_review: 'In review',
  blocked: 'Blocked',
  done: 'Done',
};
export const TASK_STATUSES = Object.keys(TASK_STATUS_LABELS) as TaskStatus[];

export const PRIORITY_LABELS: Record<Priority, string> = { low: 'Low', medium: 'Medium', high: 'High', critical: 'Critical' };
export const PRIORITIES = Object.keys(PRIORITY_LABELS) as Priority[];
