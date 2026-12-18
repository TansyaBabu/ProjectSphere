/** Types of the API. They mirror backend/internal/dto. */

export type Role = 'super_admin' | 'org_admin' | 'project_manager' | 'team_member';
export type TenantRole = Exclude<Role, 'super_admin'>;
export type ProjectStatus = 'planning' | 'active' | 'on_hold' | 'completed' | 'cancelled';
export type TaskStatus = 'todo' | 'in_progress' | 'in_review' | 'blocked' | 'done';
export type Priority = 'low' | 'medium' | 'high' | 'critical';
export type Permission =
  | 'project.create' | 'project.edit' | 'project.delete' | 'project.members'
  | 'task.create' | 'task.edit' | 'task.delete' | 'task.view_all'
  | 'comment.create' | 'attachment.upload' | 'audit.view';

export interface Page<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
}

export interface ApiError {
  code: string;
  message: string;
  request_id?: string;
  fields?: Record<string, string>;
}

export interface UserRef {
  id: string;
  name: string;
  role: Role;
  active: boolean;
}

export interface User extends UserRef {
  email: string;
  job_title: string;
  phone: string;
  last_login_at: string | null;
  created_at: string;
}

export interface Me extends User {
  organization: { id: string; name: string; slug: string } | null;
  permissions: Permission[];
}

export interface LoginResponse {
  token: string;
  expires_at: string;
  redirect: string;
  user: Me;
}

export interface TenantInput {
  name: string;
  contact_name: string;
  contact_email: string;
  contact_phone: string;
  address: string;
  website: string;
}

export interface CreateTenantInput extends TenantInput {
  slug: string;
  admin_name: string;
  admin_email: string;
  admin_password: string;
}

export interface Tenant extends TenantInput {
  id: string;
  slug: string;
  status: 'active' | 'inactive';
  created_at: string;
  user_count?: number;
  support_open?: boolean;
}

export interface Settings {
  platform_name: string;
  support_email: string;
  max_upload_mb: number;
  session_hours: number;
}
export type PublicSettings = Omit<Settings, 'session_hours'>;

export interface AuditEntry {
  id: string;
  actor_name: string;
  action: string;
  entity_type: string;
  entity_id: string | null;
  project_id: string | null;
  summary: string;
  ip?: string;
  created_at: string;
}

export interface PlatformDashboard {
  tenants: number;
  active_tenants: number;
  inactive_tenants: number;
  users: number;
  projects: number;
  tasks: number;
  recent_activity: AuditEntry[];
}

export interface SupportAccess {
  active: boolean;
  reason?: string;
  granted_by?: string;
  expires_at?: string;
}

export interface SupportView {
  tenant: Tenant;
  access: SupportAccess;
  projects_by_status: Partial<Record<ProjectStatus, number>>;
  tasks_by_status: Partial<Record<TaskStatus, number>>;
  projects: Project[];
  users: User[];
}

export type ConfigurableRole = 'project_manager' | 'team_member';
export type RoleMatrix = Record<ConfigurableRole, Record<string, boolean>>;
export interface PermissionMatrix {
  catalogue: { key: Permission; label: string; description: string }[];
  roles: RoleMatrix;
}

export interface UserInput {
  name: string;
  email: string;
  role: TenantRole;
  job_title: string;
  phone: string;
  password?: string;
}

export interface ProjectInput {
  name: string;
  code: string;
  description: string;
  status: ProjectStatus;
  priority: Priority;
  start_date: string | null;
  end_date: string | null;
  manager_id?: string;
}

export interface Project extends Omit<ProjectInput, 'manager_id'> {
  id: string;
  manager: UserRef | null;
  members?: UserRef[];
  member_count: number;
  task_count: number;
  done_count: number;
  progress: number;
  can_manage: boolean;
  created_at: string;
  updated_at: string;
}

export interface TaskInput {
  title: string;
  description: string;
  status: TaskStatus;
  priority: Priority;
  due_date: string | null;
  assignee_id: string | null;
}

export interface Task extends Omit<TaskInput, 'assignee_id'> {
  id: string;
  overdue: boolean;
  completed_at: string | null;
  project: { id: string; name: string; code: string } | null;
  assignee: UserRef | null;
  creator?: UserRef;
  can_edit: boolean;
  can_delete: boolean;
  can_move: boolean;
  created_at: string;
  updated_at: string;
}

export interface TaskComment {
  id: string;
  body: string;
  author: UserRef;
  can_delete: boolean;
  created_at: string;
}

export interface Attachment {
  id: string;
  file_name: string;
  content_type: string;
  size_bytes: number;
  uploader: UserRef;
  can_delete: boolean;
  created_at: string;
}

export interface AppNotification {
  id: string;
  kind: string;
  message: string;
  project_id: string | null;
  task_id: string | null;
  read_at: string | null;
  created_at: string;
}

export interface Dashboard {
  projects: number;
  tasks: number;
  completed_tasks: number;
  overdue_tasks: number;
  my_open_tasks: number;
  projects_by_status: Partial<Record<ProjectStatus, number>>;
  tasks_by_status: Partial<Record<TaskStatus, number>>;
  project_progress: Project[];
  overdue: Task[];
  recent_activity: AuditEntry[];
}
