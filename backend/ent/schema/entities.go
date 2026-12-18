package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

var (
	dateType = map[string]string{dialect.Postgres: "date"}
	cascade  = entsql.OnDelete(entsql.Cascade)
	restrict = entsql.OnDelete(entsql.Restrict)
	setNull  = entsql.OnDelete(entsql.SetNull)
)

// Tenant is a customer organization.
type Tenant struct{ ent.Schema }

func (Tenant) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}} }
func (Tenant) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(120),
		field.String("slug").Unique().Immutable().NotEmpty().MaxLen(60),
		field.String("contact_name").NotEmpty().MaxLen(120),
		field.String("contact_email").NotEmpty().MaxLen(254),
		field.String("contact_phone").Default("").MaxLen(30),
		field.String("address").Default("").MaxLen(300),
		field.String("website").Default("").MaxLen(200),
		field.Enum("status").Values("active", "inactive").Default("active"),
	}
}
func (Tenant) Edges() []ent.Edge { return []ent.Edge{edge.To("users", User.Type).Annotations(cascade)} }
func (Tenant) Indexes() []ent.Index {
	return []ent.Index{index.Fields("status"), index.Fields("created_at")}
}
func (Tenant) Interceptors() []ent.Interceptor { return []ent.Interceptor{ownTenantOnly()} }
func (Tenant) Hooks() []ent.Hook               { return []ent.Hook{ownTenantHook()} }

// User is a person who signs in. tenant_id is null only for super admins.
type User struct{ ent.Schema }

func (User) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}, OptionalTenantMixin{}} }
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(120),
		field.String("email").Unique().NotEmpty().MaxLen(254),
		field.String("password_hash").Sensitive().NotEmpty(),
		field.Enum("role").Values("super_admin", "org_admin", "project_manager", "team_member"),
		field.String("job_title").Default("").MaxLen(120),
		field.String("phone").Default("").MaxLen(30),
		field.Bool("active").Default(true),
		field.Time("last_login_at").Optional().Nillable(),
	}
}
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("users").Field("tenant_id").Unique().Immutable(),
		edge.To("sessions", Session.Type).Annotations(cascade),
	}
}
func (User) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "role"), index.Fields("tenant_id", "active")}
}

// Session backs each JWT so that logout and deactivation take effect at once.
type Session struct{ ent.Schema }

func (Session) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}} }
func (Session) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).Immutable(),
		field.Time("expires_at"),
		field.Time("revoked_at").Optional().Nillable(),
		field.String("ip").Default("").MaxLen(64),
		field.String("user_agent").Default("").MaxLen(300),
	}
}
func (Session) Edges() []ent.Edge {
	return []ent.Edge{edge.From("user", User.Type).Ref("sessions").Field("user_id").Unique().Required().Immutable()}
}
func (Session) Indexes() []ent.Index {
	return []ent.Index{index.Fields("user_id"), index.Fields("expires_at")}
}

// RolePermission stores a tenant's change to the default permissions of a role.
type RolePermission struct{ ent.Schema }

func (RolePermission) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}, TenantMixin{}} }
func (RolePermission) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("role").Values("project_manager", "team_member"),
		field.String("permission").NotEmpty().MaxLen(60),
		field.Bool("allowed"),
	}
}
func (RolePermission) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "role", "permission").Unique()}
}

// SupportGrant is an organization admin's explicit, time-limited permission for
// platform staff to read that organization's records.
type SupportGrant struct{ ent.Schema }

func (SupportGrant) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}, TenantMixin{}} }
func (SupportGrant) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("granted_by", uuid.UUID{}).Immutable(),
		field.String("reason").NotEmpty().MaxLen(300),
		field.Time("expires_at"),
		field.Time("revoked_at").Optional().Nillable(),
	}
}
func (SupportGrant) Edges() []ent.Edge {
	return []ent.Edge{edge.To("granter", User.Type).Field("granted_by").Unique().Required().Immutable().Annotations(cascade)}
}
func (SupportGrant) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "expires_at")}
}

// Project groups tasks and members.
type Project struct{ ent.Schema }

func (Project) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}, TenantMixin{}} }
func (Project) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(150),
		field.String("code").NotEmpty().MaxLen(12),
		field.String("description").Default("").MaxLen(4000),
		field.Enum("status").Values("planning", "active", "on_hold", "completed", "cancelled").Default("planning"),
		field.Enum("priority").Values("low", "medium", "high", "critical").Default("medium"),
		field.Time("start_date").SchemaType(dateType).Optional().Nillable(),
		field.Time("end_date").SchemaType(dateType).Optional().Nillable(),
		field.UUID("manager_id", uuid.UUID{}),
		field.UUID("created_by", uuid.UUID{}).Immutable(),
	}
}
func (Project) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("manager", User.Type).Field("manager_id").Unique().Required().Annotations(restrict),
		edge.To("creator", User.Type).Field("created_by").Unique().Required().Immutable().Annotations(restrict),
		edge.To("members", ProjectMember.Type).Annotations(cascade),
		edge.To("tasks", Task.Type).Annotations(cascade),
	}
}
func (Project) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "code").Unique(),
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "manager_id"),
	}
}

// ProjectMember links a user to a project.
type ProjectMember struct{ ent.Schema }

func (ProjectMember) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}, TenantMixin{}} }
func (ProjectMember) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("project_id", uuid.UUID{}).Immutable(),
		field.UUID("user_id", uuid.UUID{}).Immutable(),
	}
}
func (ProjectMember) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("project", Project.Type).Ref("members").Field("project_id").Unique().Required().Immutable(),
		edge.To("user", User.Type).Field("user_id").Unique().Required().Immutable().Annotations(cascade),
	}
}
func (ProjectMember) Indexes() []ent.Index {
	return []ent.Index{index.Fields("project_id", "user_id").Unique(), index.Fields("tenant_id", "user_id")}
}

// Task is a unit of work in a project.
type Task struct{ ent.Schema }

func (Task) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}, TenantMixin{}} }
func (Task) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("project_id", uuid.UUID{}).Immutable(),
		field.String("title").NotEmpty().MaxLen(200),
		field.String("description").Default("").MaxLen(8000),
		field.Enum("status").Values("todo", "in_progress", "in_review", "blocked", "done").Default("todo"),
		field.Enum("priority").Values("low", "medium", "high", "critical").Default("medium"),
		field.Time("due_date").SchemaType(dateType).Optional().Nillable(),
		field.Time("completed_at").Optional().Nillable(),
		field.UUID("assignee_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("created_by", uuid.UUID{}).Immutable(),
	}
}
func (Task) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("project", Project.Type).Ref("tasks").Field("project_id").Unique().Required().Immutable(),
		edge.To("assignee", User.Type).Field("assignee_id").Unique().Annotations(setNull),
		edge.To("creator", User.Type).Field("created_by").Unique().Required().Immutable().Annotations(restrict),
		edge.To("comments", Comment.Type).Annotations(cascade),
		edge.To("attachments", Attachment.Type).Annotations(cascade),
	}
}
func (Task) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "project_id", "status"),
		index.Fields("tenant_id", "assignee_id", "status"),
		index.Fields("tenant_id", "due_date"),
	}
}

// Comment is a message on a task.
type Comment struct{ ent.Schema }

func (Comment) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}, TenantMixin{}} }
func (Comment) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("task_id", uuid.UUID{}).Immutable(),
		field.UUID("author_id", uuid.UUID{}).Immutable(),
		field.String("body").NotEmpty().MaxLen(4000),
	}
}
func (Comment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("task", Task.Type).Ref("comments").Field("task_id").Unique().Required().Immutable(),
		edge.To("author", User.Type).Field("author_id").Unique().Required().Immutable().Annotations(restrict),
	}
}
func (Comment) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "task_id", "created_at")}
}

// Attachment is the metadata of an uploaded file.
type Attachment struct{ ent.Schema }

func (Attachment) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}, TenantMixin{}} }
func (Attachment) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("task_id", uuid.UUID{}).Immutable(),
		field.UUID("uploaded_by", uuid.UUID{}).Immutable(),
		field.String("file_name").NotEmpty().MaxLen(255),
		field.String("storage_key").Unique().Immutable().Sensitive(),
		field.String("content_type").MaxLen(150),
		field.Int64("size_bytes").NonNegative(),
		field.String("sha256").MaxLen(64),
	}
}
func (Attachment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("task", Task.Type).Ref("attachments").Field("task_id").Unique().Required().Immutable(),
		edge.To("uploader", User.Type).Field("uploaded_by").Unique().Required().Immutable().Annotations(restrict),
	}
}
func (Attachment) Indexes() []ent.Index { return []ent.Index{index.Fields("tenant_id", "task_id")} }

// Notification is an in-app alert for one user.
type Notification struct{ ent.Schema }

func (Notification) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}, TenantMixin{}} }
func (Notification) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).Immutable(),
		field.String("kind").NotEmpty().MaxLen(40),
		field.String("message").NotEmpty().MaxLen(500),
		field.UUID("project_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("task_id", uuid.UUID{}).Optional().Nillable(),
		field.Time("read_at").Optional().Nillable(),
	}
}
func (Notification) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("user", User.Type).Field("user_id").Unique().Required().Immutable().Annotations(cascade),
		edge.To("project", Project.Type).Field("project_id").Unique().Annotations(cascade),
		edge.To("task", Task.Type).Field("task_id").Unique().Annotations(cascade),
	}
}
func (Notification) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "user_id", "read_at"), index.Fields("user_id", "created_at")}
}

// AuditLog records who did what. Rows with no tenant are platform activity.
// Project and entity ids are plain columns so history survives deletion.
type AuditLog struct{ ent.Schema }

func (AuditLog) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}, OptionalTenantMixin{}} }
func (AuditLog) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("actor_id", uuid.UUID{}).Optional().Nillable().Immutable(),
		field.String("actor_name").Default("").MaxLen(120).Immutable(),
		field.String("action").NotEmpty().MaxLen(60).Immutable(),
		field.String("entity_type").NotEmpty().MaxLen(40).Immutable(),
		field.UUID("entity_id", uuid.UUID{}).Optional().Nillable().Immutable(),
		field.UUID("project_id", uuid.UUID{}).Optional().Nillable().Immutable(),
		field.String("summary").MaxLen(500).Immutable(),
		field.String("ip").Default("").MaxLen(64).Immutable(),
	}
}
func (AuditLog) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "created_at"), index.Fields("tenant_id", "project_id", "created_at")}
}

// PlatformSetting is a key/value pair managed by the super admin.
type PlatformSetting struct{ ent.Schema }

func (PlatformSetting) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}} }
func (PlatformSetting) Fields() []ent.Field {
	return []ent.Field{
		field.String("key").Unique().Immutable().NotEmpty().MaxLen(60),
		field.String("value").MaxLen(500),
	}
}
