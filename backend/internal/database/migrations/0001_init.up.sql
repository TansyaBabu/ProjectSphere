-- Initial schema. Generated from the Ent definitions in ent/schema, then formatted.


CREATE TABLE "audit_logs" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "tenant_id" uuid NULL,
    "actor_id" uuid NULL,
    "actor_name" character varying NOT NULL DEFAULT '',
    "action" character varying NOT NULL,
    "entity_type" character varying NOT NULL,
    "entity_id" uuid NULL,
    "project_id" uuid NULL,
    "summary" character varying NOT NULL,
    "ip" character varying NOT NULL DEFAULT '',
    PRIMARY KEY ("id")
);
CREATE INDEX "auditlog_tenant_id_created_at" ON "audit_logs" ("tenant_id", "created_at");
CREATE INDEX "auditlog_tenant_id_project_id_created_at" ON "audit_logs" ("tenant_id", "project_id", "created_at");

CREATE TABLE "platform_settings" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "key" character varying NOT NULL,
    "value" character varying NOT NULL,
    PRIMARY KEY ("id")
);
CREATE UNIQUE INDEX "platform_settings_key_key" ON "platform_settings" ("key");

CREATE TABLE "role_permissions" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "tenant_id" uuid NOT NULL,
    "role" character varying NOT NULL,
    "permission" character varying NOT NULL,
    "allowed" boolean NOT NULL,
    PRIMARY KEY ("id")
);
CREATE UNIQUE INDEX "rolepermission_tenant_id_role_permission" ON "role_permissions" ("tenant_id", "role", "permission");

CREATE TABLE "tenants" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "name" character varying NOT NULL,
    "slug" character varying NOT NULL,
    "contact_name" character varying NOT NULL,
    "contact_email" character varying NOT NULL,
    "contact_phone" character varying NOT NULL DEFAULT '',
    "address" character varying NOT NULL DEFAULT '',
    "website" character varying NOT NULL DEFAULT '',
    "status" character varying NOT NULL DEFAULT 'active',
    PRIMARY KEY ("id")
);
CREATE UNIQUE INDEX "tenants_slug_key" ON "tenants" ("slug");
CREATE INDEX "tenant_status" ON "tenants" ("status");
CREATE INDEX "tenant_created_at" ON "tenants" ("created_at");

CREATE TABLE "users" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "name" character varying NOT NULL,
    "email" character varying NOT NULL,
    "password_hash" character varying NOT NULL,
    "role" character varying NOT NULL,
    "job_title" character varying NOT NULL DEFAULT '',
    "phone" character varying NOT NULL DEFAULT '',
    "active" boolean NOT NULL DEFAULT true,
    "last_login_at" timestamptz NULL,
    "tenant_id" uuid NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "users_tenants_users" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON DELETE CASCADE
);
CREATE UNIQUE INDEX "users_email_key" ON "users" ("email");
CREATE INDEX "user_tenant_id_role" ON "users" ("tenant_id", "role");
CREATE INDEX "user_tenant_id_active" ON "users" ("tenant_id", "active");

CREATE TABLE "projects" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "tenant_id" uuid NOT NULL,
    "name" character varying NOT NULL,
    "code" character varying NOT NULL,
    "description" character varying NOT NULL DEFAULT '',
    "status" character varying NOT NULL DEFAULT 'planning',
    "priority" character varying NOT NULL DEFAULT 'medium',
    "start_date" date NULL,
    "end_date" date NULL,
    "manager_id" uuid NOT NULL,
    "created_by" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "projects_users_manager" FOREIGN KEY ("manager_id") REFERENCES "users" ("id") ON DELETE RESTRICT,
    CONSTRAINT "projects_users_creator" FOREIGN KEY ("created_by") REFERENCES "users" ("id") ON DELETE RESTRICT
);
CREATE UNIQUE INDEX "project_tenant_id_code" ON "projects" ("tenant_id", "code");
CREATE INDEX "project_tenant_id_status" ON "projects" ("tenant_id", "status");
CREATE INDEX "project_tenant_id_manager_id" ON "projects" ("tenant_id", "manager_id");

CREATE TABLE "tasks" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "tenant_id" uuid NOT NULL,
    "title" character varying NOT NULL,
    "description" character varying NOT NULL DEFAULT '',
    "status" character varying NOT NULL DEFAULT 'todo',
    "priority" character varying NOT NULL DEFAULT 'medium',
    "due_date" date NULL,
    "completed_at" timestamptz NULL,
    "project_id" uuid NOT NULL,
    "assignee_id" uuid NULL,
    "created_by" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "tasks_projects_tasks" FOREIGN KEY ("project_id") REFERENCES "projects" ("id") ON DELETE CASCADE,
    CONSTRAINT "tasks_users_assignee" FOREIGN KEY ("assignee_id") REFERENCES "users" ("id") ON DELETE SET NULL,
    CONSTRAINT "tasks_users_creator" FOREIGN KEY ("created_by") REFERENCES "users" ("id") ON DELETE RESTRICT
);
CREATE INDEX "task_tenant_id_project_id_status" ON "tasks" ("tenant_id", "project_id", "status");
CREATE INDEX "task_tenant_id_assignee_id_status" ON "tasks" ("tenant_id", "assignee_id", "status");
CREATE INDEX "task_tenant_id_due_date" ON "tasks" ("tenant_id", "due_date");

CREATE TABLE "attachments" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "tenant_id" uuid NOT NULL,
    "file_name" character varying NOT NULL,
    "storage_key" character varying NOT NULL,
    "content_type" character varying NOT NULL,
    "size_bytes" bigint NOT NULL,
    "sha256" character varying NOT NULL,
    "uploaded_by" uuid NOT NULL,
    "task_id" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "attachments_users_uploader" FOREIGN KEY ("uploaded_by") REFERENCES "users" ("id") ON DELETE RESTRICT,
    CONSTRAINT "attachments_tasks_attachments" FOREIGN KEY ("task_id") REFERENCES "tasks" ("id") ON DELETE CASCADE
);
CREATE UNIQUE INDEX "attachments_storage_key_key" ON "attachments" ("storage_key");
CREATE INDEX "attachment_tenant_id_task_id" ON "attachments" ("tenant_id", "task_id");

CREATE TABLE "comments" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "tenant_id" uuid NOT NULL,
    "body" character varying NOT NULL,
    "author_id" uuid NOT NULL,
    "task_id" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "comments_users_author" FOREIGN KEY ("author_id") REFERENCES "users" ("id") ON DELETE RESTRICT,
    CONSTRAINT "comments_tasks_comments" FOREIGN KEY ("task_id") REFERENCES "tasks" ("id") ON DELETE CASCADE
);
CREATE INDEX "comment_tenant_id_task_id_created_at" ON "comments" ("tenant_id", "task_id", "created_at");

CREATE TABLE "notifications" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "tenant_id" uuid NOT NULL,
    "kind" character varying NOT NULL,
    "message" character varying NOT NULL,
    "read_at" timestamptz NULL,
    "user_id" uuid NOT NULL,
    "project_id" uuid NULL,
    "task_id" uuid NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "notifications_users_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE,
    CONSTRAINT "notifications_projects_project" FOREIGN KEY ("project_id") REFERENCES "projects" ("id") ON DELETE CASCADE,
    CONSTRAINT "notifications_tasks_task" FOREIGN KEY ("task_id") REFERENCES "tasks" ("id") ON DELETE CASCADE
);
CREATE INDEX "notification_tenant_id_user_id_read_at" ON "notifications" ("tenant_id", "user_id", "read_at");
CREATE INDEX "notification_user_id_created_at" ON "notifications" ("user_id", "created_at");

CREATE TABLE "project_members" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "tenant_id" uuid NOT NULL,
    "project_id" uuid NOT NULL,
    "user_id" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "project_members_projects_members" FOREIGN KEY ("project_id") REFERENCES "projects" ("id") ON DELETE CASCADE,
    CONSTRAINT "project_members_users_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE
);
CREATE UNIQUE INDEX "projectmember_project_id_user_id" ON "project_members" ("project_id", "user_id");
CREATE INDEX "projectmember_tenant_id_user_id" ON "project_members" ("tenant_id", "user_id");

CREATE TABLE "sessions" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "expires_at" timestamptz NOT NULL,
    "revoked_at" timestamptz NULL,
    "ip" character varying NOT NULL DEFAULT '',
    "user_agent" character varying NOT NULL DEFAULT '',
    "user_id" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "sessions_users_sessions" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE
);
CREATE INDEX "session_user_id" ON "sessions" ("user_id");
CREATE INDEX "session_expires_at" ON "sessions" ("expires_at");

CREATE TABLE "support_grants" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "tenant_id" uuid NOT NULL,
    "reason" character varying NOT NULL,
    "expires_at" timestamptz NOT NULL,
    "revoked_at" timestamptz NULL,
    "granted_by" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "support_grants_users_granter" FOREIGN KEY ("granted_by") REFERENCES "users" ("id") ON DELETE CASCADE
);
CREATE INDEX "supportgrant_tenant_id_expires_at" ON "support_grants" ("tenant_id", "expires_at");
