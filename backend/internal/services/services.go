// Package services holds the business rules: who may do what, validation that
// needs the database, transactions, audit entries and notifications.
package services

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/apperr"
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/storage"
)

// Services groups every service.
type Services struct {
	Auth          *AuthService
	Platform      *PlatformService
	Organization  *OrganizationService
	Users         *UserService
	Projects      *ProjectService
	Tasks         *TaskService
	Collaboration *CollaborationService
	Activity      *ActivityService
}

// New wires the services together.
func New(store *repository.Store, tokens *auth.Tokens, files *storage.Local, log *slog.Logger) *Services {
	b := base{store: store, log: log}
	platform := &PlatformService{b}
	projects := &ProjectService{base: b, files: files}
	tasks := &TaskService{base: b, files: files}
	return &Services{
		Auth:          &AuthService{base: b, tokens: tokens, platform: platform},
		Platform:      platform,
		Organization:  &OrganizationService{b},
		Users:         &UserService{b},
		Projects:      projects,
		Tasks:         tasks,
		Collaboration: &CollaborationService{base: b, tasks: tasks, files: files, platform: platform},
		Activity:      &ActivityService{base: b, projects: projects},
	}
}

type base struct {
	store *repository.Store
	log   *slog.Logger
}

type event struct {
	action, entity      string
	entityID, projectID *uuid.UUID
	summary             string
}

// record writes an audit entry with the same store (and so the same transaction) as the change.
func record(ctx context.Context, s *repository.Store, p auth.Principal, e event) error {
	return s.Audit.Create(ctx, repository.AuditInput{ActorID: &p.UserID, ActorName: p.Name, Action: e.action,
		EntityType: e.entity, EntityID: e.entityID, ProjectID: e.projectID, Summary: e.summary, IP: p.IP})
}

// notify alerts users once each and never the person who acted.
func notify(ctx context.Context, s *repository.Store, p auth.Principal, to []uuid.UUID, in repository.NotificationInput) error {
	seen := map[uuid.UUID]bool{uuid.Nil: true, p.UserID: true}
	var users []uuid.UUID
	for _, id := range to {
		if !seen[id] {
			seen[id] = true
			users = append(users, id)
		}
	}
	return s.Notifications.CreateFor(ctx, users, in)
}

func viewer(p auth.Principal) repository.Viewer {
	return repository.Viewer{UserID: p.UserID, All: p.IsOrgAdmin(), ProjectTasks: p.Can(auth.TaskViewAll)}
}

// found turns a missing row into a 404. Rows of other tenants and rows the user
// may not see are missing too, so all three look the same from outside.
func found(err error, what string) error {
	if ent.IsNotFound(err) {
		return apperr.NotFound(what)
	}
	return err
}

// Today is the current UTC day; a task is overdue the day after its due date.
func Today() time.Time { return time.Now().UTC().Truncate(24 * time.Hour) }

func (b base) removeFiles(files *storage.Local, keys []string) {
	for _, k := range keys {
		if err := files.Delete(k); err != nil {
			b.log.Error("could not remove stored file", "error", err)
		}
	}
}
