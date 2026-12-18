package repository

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/auditlog"
	"github.com/aurex/projectsphere/backend/ent/notification"
	"github.com/aurex/projectsphere/backend/ent/platformsetting"
)

// NotificationRepo stores in-app alerts.
type NotificationRepo struct{ c *ent.Client }

// NotificationInput describes an alert to send.
type NotificationInput struct {
	Kind, Message     string
	ProjectID, TaskID *uuid.UUID
}

// CreateFor sends one alert to several users.
func (r *NotificationRepo) CreateFor(ctx context.Context, users []uuid.UUID, in NotificationInput) error {
	if len(users) == 0 {
		return nil
	}
	rows := make([]*ent.NotificationCreate, len(users))
	for i, u := range users {
		rows[i] = r.c.Notification.Create().SetUserID(u).SetKind(in.Kind).SetMessage(in.Message).
			SetNillableProjectID(in.ProjectID).SetNillableTaskID(in.TaskID)
	}
	return r.c.Notification.CreateBulk(rows...).Exec(ctx)
}

// List returns one page of a user's alerts and the total.
func (r *NotificationRepo) List(ctx context.Context, userID uuid.UUID, unreadOnly bool, p Page) ([]*ent.Notification, int, error) {
	q := r.c.Notification.Query().Where(notification.UserID(userID))
	if unreadOnly {
		q.Where(notification.ReadAtIsNil())
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := q.Order(notification.ByCreatedAt(sql.OrderDesc()), notification.ByID()).Offset(p.offset()).Limit(p.Size).All(ctx)
	return items, total, err
}

// Unread counts a user's unread alerts.
func (r *NotificationRepo) Unread(ctx context.Context, userID uuid.UUID) (int, error) {
	return r.c.Notification.Query().Where(notification.UserID(userID), notification.ReadAtIsNil()).Count(ctx)
}

// MarkRead marks one alert (or all, with uuid.Nil) of a user as read.
func (r *NotificationRepo) MarkRead(ctx context.Context, userID, id uuid.UUID) (int, error) {
	if id != uuid.Nil {
		exists, err := r.c.Notification.Query().Where(notification.ID(id), notification.UserID(userID)).Exist(ctx)
		if err != nil || !exists {
			return 0, err
		}
		_, err = r.c.Notification.Update().Where(notification.ID(id), notification.UserID(userID), notification.ReadAtIsNil()).
			SetReadAt(time.Now()).Save(ctx)
		return 1, err
	}
	return r.c.Notification.Update().Where(notification.UserID(userID), notification.ReadAtIsNil()).
		SetReadAt(time.Now()).Save(ctx)
}

// AuditRepo stores the activity history. It has no update or delete.
type AuditRepo struct{ c *ent.Client }

// AuditInput describes one event.
type AuditInput struct {
	ActorID             *uuid.UUID
	ActorName           string
	Action, EntityType  string
	EntityID, ProjectID *uuid.UUID
	Summary, IP         string
}

// Create records an event in the scope of the context.
func (r *AuditRepo) Create(ctx context.Context, in AuditInput) error {
	if s := []rune(in.Summary); len(s) > 400 {
		in.Summary = string(s[:400]) + "…"
	}
	return r.c.AuditLog.Create().SetNillableActorID(in.ActorID).SetActorName(in.ActorName).SetAction(in.Action).
		SetEntityType(in.EntityType).SetNillableEntityID(in.EntityID).SetNillableProjectID(in.ProjectID).
		SetSummary(in.Summary).SetIP(in.IP).Exec(ctx)
}

// AuditFilter narrows the history. Projects limits it to some projects; nil means no limit.
type AuditFilter struct {
	Search, EntityType string
	ActorID            uuid.UUID
	From, To           *time.Time
	Projects           []uuid.UUID
	Page
}

// List returns one page of events and the total.
func (r *AuditRepo) List(ctx context.Context, f AuditFilter) ([]*ent.AuditLog, int, error) {
	q := r.c.AuditLog.Query()
	if f.Projects != nil {
		q.Where(auditlog.ProjectIDIn(f.Projects...))
	}
	if f.Search != "" {
		q.Where(auditlog.Or(auditlog.SummaryContainsFold(f.Search), auditlog.ActorNameContainsFold(f.Search), auditlog.ActionContainsFold(f.Search)))
	}
	if f.EntityType != "" {
		q.Where(auditlog.EntityType(f.EntityType))
	}
	if f.ActorID != uuid.Nil {
		q.Where(auditlog.ActorID(f.ActorID))
	}
	if f.From != nil {
		q.Where(auditlog.CreatedAtGTE(*f.From))
	}
	if f.To != nil {
		q.Where(auditlog.CreatedAtLT(f.To.AddDate(0, 0, 1)))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := q.Order(auditlog.ByCreatedAt(direction(f.Desc)), auditlog.ByID()).Offset(f.offset()).Limit(f.Size).All(ctx)
	return items, total, err
}

// SettingRepo stores platform settings.
type SettingRepo struct{ c *ent.Client }

// All returns every stored setting.
func (r *SettingRepo) All(ctx context.Context) (map[string]string, error) {
	rows, err := r.c.PlatformSetting.Query().All(ctx)
	out := map[string]string{}
	for _, s := range rows {
		out[s.Key] = s.Value
	}
	return out, err
}

// Set writes one setting. Call it in a transaction.
func (r *SettingRepo) Set(ctx context.Context, key, value string) error {
	n, err := r.c.PlatformSetting.Update().Where(platformsetting.Key(key)).SetValue(value).Save(ctx)
	if err != nil || n > 0 {
		return err
	}
	return r.c.PlatformSetting.Create().SetKey(key).SetValue(value).Exec(ctx)
}
