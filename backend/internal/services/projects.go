package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/apperr"
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/storage"
)

// ProjectService manages projects and their members.
type ProjectService struct {
	base
	files *storage.Local
}

// mayIn reports whether a permission applies inside a project the caller can
// see. Organization admins: everywhere. Project managers: projects they manage.
// Team members, if their admin gave them the permission: projects they are in.
func mayIn(p auth.Principal, pr *ent.Project, perm auth.Permission) bool {
	switch p.Role {
	case auth.RoleOrgAdmin:
		return true
	case auth.RoleProjectManager:
		return p.Can(perm) && pr.ManagerID == p.UserID
	case auth.RoleTeamMember:
		return p.Can(perm) && inProject(pr, p.UserID)
	}
	return false
}

func inProject(pr *ent.Project, userID uuid.UUID) bool {
	if pr.ManagerID == userID {
		return true
	}
	for _, m := range pr.Edges.Members {
		if m.UserID == userID {
			return true
		}
	}
	return false
}

// visible loads a project the caller can see and checks a permission in it.
func visible(ctx context.Context, s *repository.Store, p auth.Principal, id uuid.UUID, perm auth.Permission) (*ent.Project, error) {
	pr, err := s.Projects.Get(ctx, viewer(p), id)
	if err != nil {
		return nil, found(err, "Project")
	}
	if perm != "" && !mayIn(p, pr, perm) {
		return nil, apperr.Forbidden("You do not have permission to do this in this project")
	}
	return pr, nil
}

func withProgress(ctx context.Context, s *repository.Store, rows []*ent.Project, p auth.Principal) ([]dto.Project, error) {
	progress, err := s.Tasks.ProgressOf(ctx, dto.Map(rows, func(pr *ent.Project) uuid.UUID { return pr.ID }))
	if err != nil {
		return nil, err
	}
	return dto.Map(rows, func(pr *ent.Project) dto.Project {
		n := progress[pr.ID]
		return dto.NewProject(pr, n.Total, n.Done, mayIn(p, pr, auth.ProjectEdit))
	}), nil
}

// List returns the projects the caller can see.
func (s *ProjectService) List(ctx context.Context, p auth.Principal, f repository.ProjectFilter) (dto.List[dto.Project], error) {
	out := dto.List[dto.Project]{Page: f.Number, PageSize: f.Size}
	rows, total, err := s.store.Projects.List(ctx, viewer(p), f)
	if err != nil {
		return out, err
	}
	out.Total = total
	out.Items, err = withProgress(ctx, s.store, rows, p)
	return out, err
}

// Get returns one project.
func (s *ProjectService) Get(ctx context.Context, p auth.Principal, id uuid.UUID) (dto.Project, error) {
	pr, err := visible(ctx, s.store, p, id, "")
	if err != nil {
		return dto.Project{}, err
	}
	rows, err := withProgress(ctx, s.store, []*ent.Project{pr}, p)
	if err != nil {
		return dto.Project{}, err
	}
	return rows[0], nil
}

func (s *ProjectService) input(ctx context.Context, tx *repository.Store, in dto.ProjectRequest, manager, except uuid.UUID) (repository.ProjectInput, error) {
	out := repository.ProjectInput{Name: in.Name, Code: strings.ToUpper(in.Code), Description: in.Description, Status: in.Status,
		Priority: in.Priority, StartDate: in.StartDate.Ptr(), EndDate: in.EndDate.Ptr(), ManagerID: manager}
	if in.ManagerID != "" {
		out.ManagerID = uuid.MustParse(in.ManagerID) // format checked by the request validator
	}
	if out.StartDate != nil && out.EndDate != nil && out.EndDate.Before(*out.StartDate) {
		return out, apperr.Field("end_date", "The end date must be on or after the start date")
	}
	taken, err := tx.Projects.CodeTaken(ctx, out.Code, except)
	if err != nil {
		return out, err
	}
	if taken {
		return out, apperr.Field("code", "Another project already uses this code")
	}
	if out.ManagerID == manager && except != uuid.Nil {
		return out, nil // unchanged manager
	}
	m, err := tx.Users.Get(ctx, out.ManagerID)
	if ent.IsNotFound(err) {
		return out, apperr.Field("manager_id", "Choose a person from your organization")
	}
	if err != nil {
		return out, err
	}
	if !m.Active || string(m.Role) == auth.RoleTeamMember {
		return out, apperr.Field("manager_id", "The manager must be an active project manager or admin")
	}
	return out, nil
}

// Create adds a project. Without a chosen manager the caller manages it.
func (s *ProjectService) Create(ctx context.Context, p auth.Principal, in dto.ProjectRequest) (dto.Project, error) {
	if !p.Can(auth.ProjectCreate) {
		return dto.Project{}, apperr.Forbidden("You do not have permission to create projects")
	}
	if p.Role == auth.RoleTeamMember && in.ManagerID == "" {
		return dto.Project{}, apperr.Field("manager_id", "Choose a project manager")
	}
	var id uuid.UUID
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		input, err := s.input(ctx, tx, in, p.UserID, uuid.Nil)
		if err != nil {
			return err
		}
		pr, err := tx.Projects.Create(ctx, input, p.UserID)
		if err != nil {
			return err
		}
		id = pr.ID
		if input.ManagerID != p.UserID && !p.IsOrgAdmin() {
			if err := tx.Projects.AddMember(ctx, id, p.UserID); err != nil { // keep the creator in the project
				return err
			}
		}
		if err := notify(ctx, tx, p, []uuid.UUID{input.ManagerID}, repository.NotificationInput{Kind: "project_manager",
			Message: p.Name + " made you manager of " + pr.Name, ProjectID: &id}); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"project.created", "project", &id, &id, "Created project " + pr.Name})
	})
	if err != nil {
		return dto.Project{}, err
	}
	return s.Get(ctx, p, id)
}

// Update edits a project.
func (s *ProjectService) Update(ctx context.Context, p auth.Principal, id uuid.UUID, in dto.ProjectRequest) (dto.Project, error) {
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		pr, err := visible(ctx, tx, p, id, auth.ProjectEdit)
		if err != nil {
			return err
		}
		input, err := s.input(ctx, tx, in, pr.ManagerID, id)
		if err != nil {
			return err
		}
		if err := tx.Projects.Update(ctx, id, input); err != nil {
			return err
		}
		summary := "Updated project " + input.Name
		if string(pr.Status) != input.Status {
			summary = fmt.Sprintf("Moved project %s from %s to %s", input.Name, words(string(pr.Status)), words(input.Status))
		}
		if input.ManagerID != pr.ManagerID {
			if !inMembers(pr, pr.ManagerID) { // the previous manager stays on as a member
				if err := tx.Projects.AddMember(ctx, id, pr.ManagerID); err != nil {
					return err
				}
			}
			if err := notify(ctx, tx, p, []uuid.UUID{input.ManagerID}, repository.NotificationInput{Kind: "project_manager",
				Message: p.Name + " made you manager of " + input.Name, ProjectID: &id}); err != nil {
				return err
			}
		}
		return record(ctx, tx, p, event{"project.updated", "project", &id, &id, summary})
	})
	if err != nil {
		return dto.Project{}, err
	}
	return s.Get(ctx, p, id)
}

func words(status string) string {
	if status == "todo" {
		return "to do"
	}
	return strings.ReplaceAll(status, "_", " ")
}

func inMembers(pr *ent.Project, userID uuid.UUID) bool {
	for _, m := range pr.Edges.Members {
		if m.UserID == userID {
			return true
		}
	}
	return false
}

// Delete removes a project with its tasks and files.
func (s *ProjectService) Delete(ctx context.Context, p auth.Principal, id uuid.UUID) error {
	var keys []string
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		pr, err := visible(ctx, tx, p, id, auth.ProjectDelete)
		if err != nil {
			return err
		}
		if keys, err = tx.Attachments.KeysOfProject(ctx, id); err != nil {
			return err
		}
		if err := tx.Projects.Delete(ctx, id); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"project.deleted", "project", &id, &id, "Deleted project " + pr.Name})
	})
	if err != nil {
		return err
	}
	s.removeFiles(s.files, keys) // only after the commit, so a rollback never loses files
	return nil
}

// AddMember adds an active person of the organization to a project.
func (s *ProjectService) AddMember(ctx context.Context, p auth.Principal, id, userID uuid.UUID) (dto.Project, error) {
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		pr, err := visible(ctx, tx, p, id, auth.MemberManage)
		if err != nil {
			return err
		}
		u, err := tx.Users.Get(ctx, userID)
		if err != nil && !ent.IsNotFound(err) {
			return err
		}
		if err != nil || !u.Active {
			return apperr.Field("user_id", "Choose an active person from your organization")
		}
		if inProject(pr, userID) {
			return apperr.Conflict(u.Name + " is already in this project")
		}
		if err := tx.Projects.AddMember(ctx, id, userID); err != nil {
			return err
		}
		if err := notify(ctx, tx, p, []uuid.UUID{userID}, repository.NotificationInput{Kind: "project_member",
			Message: p.Name + " added you to " + pr.Name, ProjectID: &id}); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"project.member_added", "project", &id, &id, "Added " + u.Name + " to " + pr.Name})
	})
	if err != nil {
		return dto.Project{}, err
	}
	return s.Get(ctx, p, id)
}

// RemoveMember takes a person off a project once they have no open tasks in it.
func (s *ProjectService) RemoveMember(ctx context.Context, p auth.Principal, id, userID uuid.UUID) error {
	return s.store.Tx(ctx, func(tx *repository.Store) error {
		pr, err := visible(ctx, tx, p, id, auth.MemberManage)
		if err != nil {
			return err
		}
		open, err := tx.Tasks.CountOpenFor(ctx, userID, id)
		if err != nil {
			return err
		}
		if open > 0 && inMembers(pr, userID) && pr.ManagerID != userID {
			return apperr.Conflict(fmt.Sprintf("This person still has %d open task(s) here. Reassign them first", open))
		}
		n, err := tx.Projects.RemoveMember(ctx, id, userID)
		if err != nil {
			return err
		}
		if n == 0 {
			return apperr.NotFound("Member")
		}
		u, err := tx.Users.Get(ctx, userID)
		if err != nil {
			return err
		}
		return record(ctx, tx, p, event{"project.member_removed", "project", &id, &id, "Removed " + u.Name + " from " + pr.Name})
	})
}
