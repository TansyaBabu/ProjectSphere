-- Tenant integrity enforced by the database itself.
--
-- Every reference between tenant-owned rows also carries tenant_id, so a row in
-- one tenant can never point at a project, task or user in another one, even if
-- application code has a bug. Ent cannot express composite foreign keys, so they
-- live in this hand-written migration.

ALTER TABLE "users" ADD CONSTRAINT "users_tenant_id_id_key" UNIQUE ("tenant_id", "id");
ALTER TABLE "projects" ADD CONSTRAINT "projects_tenant_id_id_key" UNIQUE ("tenant_id", "id");
ALTER TABLE "tasks" ADD CONSTRAINT "tasks_tenant_id_id_key" UNIQUE ("tenant_id", "id");

ALTER TABLE "role_permissions" ADD CONSTRAINT "role_permissions_tenant_fk" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON DELETE CASCADE;
ALTER TABLE "support_grants" ADD CONSTRAINT "support_grants_tenant_fk" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON DELETE CASCADE;
ALTER TABLE "projects" ADD CONSTRAINT "projects_tenant_fk" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON DELETE CASCADE;
ALTER TABLE "project_members" ADD CONSTRAINT "project_members_tenant_fk" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON DELETE CASCADE;
ALTER TABLE "tasks" ADD CONSTRAINT "tasks_tenant_fk" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON DELETE CASCADE;
ALTER TABLE "comments" ADD CONSTRAINT "comments_tenant_fk" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON DELETE CASCADE;
ALTER TABLE "attachments" ADD CONSTRAINT "attachments_tenant_fk" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON DELETE CASCADE;
ALTER TABLE "notifications" ADD CONSTRAINT "notifications_tenant_fk" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON DELETE CASCADE;
ALTER TABLE "audit_logs" ADD CONSTRAINT "audit_logs_tenant_fk" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON DELETE CASCADE;

ALTER TABLE "projects" ADD CONSTRAINT "projects_manager_id_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "manager_id") REFERENCES "users" ("tenant_id", "id") ON DELETE NO ACTION;
ALTER TABLE "projects" ADD CONSTRAINT "projects_created_by_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "created_by") REFERENCES "users" ("tenant_id", "id") ON DELETE NO ACTION;
ALTER TABLE "project_members" ADD CONSTRAINT "project_members_project_id_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "project_id") REFERENCES "projects" ("tenant_id", "id") ON DELETE CASCADE;
ALTER TABLE "project_members" ADD CONSTRAINT "project_members_user_id_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "user_id") REFERENCES "users" ("tenant_id", "id") ON DELETE CASCADE;
ALTER TABLE "tasks" ADD CONSTRAINT "tasks_project_id_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "project_id") REFERENCES "projects" ("tenant_id", "id") ON DELETE CASCADE;
ALTER TABLE "tasks" ADD CONSTRAINT "tasks_assignee_id_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "assignee_id") REFERENCES "users" ("tenant_id", "id") ON DELETE NO ACTION;
ALTER TABLE "tasks" ADD CONSTRAINT "tasks_created_by_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "created_by") REFERENCES "users" ("tenant_id", "id") ON DELETE NO ACTION;
ALTER TABLE "comments" ADD CONSTRAINT "comments_task_id_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "task_id") REFERENCES "tasks" ("tenant_id", "id") ON DELETE CASCADE;
ALTER TABLE "comments" ADD CONSTRAINT "comments_author_id_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "author_id") REFERENCES "users" ("tenant_id", "id") ON DELETE NO ACTION;
ALTER TABLE "attachments" ADD CONSTRAINT "attachments_task_id_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "task_id") REFERENCES "tasks" ("tenant_id", "id") ON DELETE CASCADE;
ALTER TABLE "attachments" ADD CONSTRAINT "attachments_uploaded_by_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "uploaded_by") REFERENCES "users" ("tenant_id", "id") ON DELETE NO ACTION;
ALTER TABLE "notifications" ADD CONSTRAINT "notifications_user_id_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "user_id") REFERENCES "users" ("tenant_id", "id") ON DELETE CASCADE;
ALTER TABLE "notifications" ADD CONSTRAINT "notifications_project_id_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "project_id") REFERENCES "projects" ("tenant_id", "id") ON DELETE CASCADE;
ALTER TABLE "notifications" ADD CONSTRAINT "notifications_task_id_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "task_id") REFERENCES "tasks" ("tenant_id", "id") ON DELETE CASCADE;
ALTER TABLE "support_grants" ADD CONSTRAINT "support_grants_granted_by_same_tenant_fk"
    FOREIGN KEY ("tenant_id", "granted_by") REFERENCES "users" ("tenant_id", "id") ON DELETE CASCADE;

-- Only super admins live outside a tenant.
ALTER TABLE "users" ADD CONSTRAINT "users_tenant_matches_role" CHECK (("role" = 'super_admin') = ("tenant_id" IS NULL));
ALTER TABLE "users" ADD CONSTRAINT "users_role_valid" CHECK ("role" IN ('super_admin', 'org_admin', 'project_manager', 'team_member'));
ALTER TABLE "users" ADD CONSTRAINT "users_email_lowercase" CHECK ("email" = lower("email"));
ALTER TABLE "tenants" ADD CONSTRAINT "tenants_status_valid" CHECK ("status" IN ('active', 'inactive'));
ALTER TABLE "tenants" ADD CONSTRAINT "tenants_slug_format" CHECK ("slug" ~ '^[a-z0-9]+(-[a-z0-9]+)*$');
ALTER TABLE "role_permissions" ADD CONSTRAINT "role_permissions_role_valid" CHECK ("role" IN ('project_manager', 'team_member'));
ALTER TABLE "projects" ADD CONSTRAINT "projects_status_valid" CHECK ("status" IN ('planning', 'active', 'on_hold', 'completed', 'cancelled'));
ALTER TABLE "projects" ADD CONSTRAINT "projects_priority_valid" CHECK ("priority" IN ('low', 'medium', 'high', 'critical'));
ALTER TABLE "projects" ADD CONSTRAINT "projects_dates_ordered" CHECK ("end_date" IS NULL OR "start_date" IS NULL OR "end_date" >= "start_date");
ALTER TABLE "tasks" ADD CONSTRAINT "tasks_status_valid" CHECK ("status" IN ('todo', 'in_progress', 'in_review', 'blocked', 'done'));
ALTER TABLE "tasks" ADD CONSTRAINT "tasks_priority_valid" CHECK ("priority" IN ('low', 'medium', 'high', 'critical'));
ALTER TABLE "tasks" ADD CONSTRAINT "tasks_completed_when_done" CHECK (("status" = 'done') = ("completed_at" IS NOT NULL));
ALTER TABLE "attachments" ADD CONSTRAINT "attachments_size_valid" CHECK ("size_bytes" >= 0);
