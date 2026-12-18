package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/apperr"
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/storage"
)

// TaskService manages tasks.
type TaskService struct {
	base
	files *storage.Local
}

func mayMove(p auth.Principal, t *ent.Task) bool {
	return (t.AssigneeID != nil && *t.AssigneeID == p.UserID) || mayIn(p, t.Edges.Project, auth.TaskEdit)
}

func newTask(p auth.Principal, t *ent.Task) dto.Task {
	out := dto.NewTask(t, Today())
	if t.Edges.Project != nil {
		out.CanEdit = mayIn(p, t.Edges.Project, auth.TaskEdit)
		out.CanDelete = mayIn(p, t.Edges.Project, auth.TaskDelete)
		out.CanMove = mayMove(p, t)
	}
	return out
}

func visibleTask(ctx context.Context, s *repository.Store, p auth.Principal, id uuid.UUID) (*ent.Task, error) {
	t, err := s.Tasks.Get(ctx, viewer(p), id)
	return t, found(err, "Task")
}

// List returns the tasks the caller can see.
func (s *TaskService) List(ctx context.Context, p auth.Principal, f repository.TaskFilter) (dto.List[dto.Task], error) {
	f.Today = Today()
	rows, total, err := s.store.Tasks.List(ctx, viewer(p), f)
	return dto.List[dto.Task]{Items: dto.Map(rows, func(t *ent.Task) dto.Task { return newTask(p, t) }),
		Total: total, Page: f.Number, PageSize: f.Size}, err
}

// Get returns one task.
func (s *TaskService) Get(ctx context.Context, p auth.Principal, id uuid.UUID) (dto.Task, error) {
	t, err := visibleTask(ctx, s.store, p, id)
	if err != nil {
		return dto.Task{}, err
	}
	return newTask(p, t), nil
}

func taskInput(in dto.TaskRequest) repository.TaskInput {
	out := repository.TaskInput{Title: in.Title, Description: in.Description, Status: in.Status, Priority: in.Priority, DueDate: in.DueDate.Ptr()}
	if in.AssigneeID != nil && *in.AssigneeID != "" {
		id := uuid.MustParse(*in.AssigneeID) // format checked by the request validator
		out.AssigneeID = &id
	}
	return out
}

// checkAssignee makes sure the owner is an active person who is in the project.
func checkAssignee(ctx context.Context, tx *repository.Store, pr *ent.Project, id *uuid.UUID) error {
	if id == nil {
		return nil
	}
	u, err := tx.Users.Get(ctx, *id)
	if err != nil && !ent.IsNotFound(err) {
		return err
	}
	if err != nil || !u.Active || !inProject(pr, *id) {
		return apperr.Field("assignee_id", "Choose an active member of this project")
	}
	return nil
}

func sameUser(a, b *uuid.UUID) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }

func notifyAssigned(ctx context.Context, tx *repository.Store, p auth.Principal, t uuid.UUID, pr *ent.Project, title string, to *uuid.UUID) error {
	if to == nil {
		return nil
	}
	return notify(ctx, tx, p, []uuid.UUID{*to}, repository.NotificationInput{Kind: "task_assigned",
		Message: fmt.Sprintf("%s assigned you “%s” in %s", p.Name, title, pr.Name), ProjectID: &pr.ID, TaskID: &t})
}

// Create adds a task to a project.
func (s *TaskService) Create(ctx context.Context, p auth.Principal, in dto.CreateTaskRequest) (dto.Task, error) {
	var id uuid.UUID
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		pr, err := visible(ctx, tx, p, uuid.MustParse(in.ProjectID), auth.TaskCreate)
		if err != nil {
			return err
		}
		if pr.Status == "completed" || pr.Status == "cancelled" {
			return apperr.Conflict("This project is " + string(pr.Status) + ". Reopen it to add tasks")
		}
		input := taskInput(in.TaskRequest)
		if err := checkAssignee(ctx, tx, pr, input.AssigneeID); err != nil {
			return err
		}
		t, err := tx.Tasks.Create(ctx, pr.ID, input, p.UserID)
		if err != nil {
			return err
		}
		id = t.ID
		if err := notifyAssigned(ctx, tx, p, id, pr, t.Title, input.AssigneeID); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"task.created", "task", &id, &pr.ID, "Created task " + t.Title})
	})
	if err != nil {
		return dto.Task{}, err
	}
	// Read back without the visibility filter: a creator may not be allowed to see it later.
	t, err := s.store.Tasks.Get(ctx, repository.Viewer{All: true}, id)
	if err != nil {
		return dto.Task{}, err
	}
	return newTask(p, t), nil
}

// Update edits a task.
func (s *TaskService) Update(ctx context.Context, p auth.Principal, id uuid.UUID, in dto.TaskRequest) (dto.Task, error) {
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		t, err := visibleTask(ctx, tx, p, id)
		if err != nil {
			return err
		}
		pr := t.Edges.Project
		if !mayIn(p, pr, auth.TaskEdit) {
			return apperr.Forbidden("You can change the status of this task, but not its details")
		}
		input := taskInput(in)
		reassigned := !sameUser(t.AssigneeID, input.AssigneeID)
		if reassigned {
			if err := checkAssignee(ctx, tx, pr, input.AssigneeID); err != nil {
				return err
			}
		}
		if err := tx.Tasks.Update(ctx, t, input); err != nil {
			return err
		}
		if reassigned {
			if err := notifyAssigned(ctx, tx, p, id, pr, input.Title, input.AssigneeID); err != nil {
				return err
			}
		}
		summary := "Updated task " + input.Title
		if string(t.Status) != input.Status {
			summary = fmt.Sprintf("Moved task %s from %s to %s", input.Title, words(string(t.Status)), words(input.Status))
			if err := s.notifyMoved(ctx, tx, p, t, input.Status, input.AssigneeID); err != nil {
				return err
			}
		}
		return record(ctx, tx, p, event{"task.updated", "task", &id, &pr.ID, summary})
	})
	if err != nil {
		return dto.Task{}, err
	}
	t, err := s.store.Tasks.Get(ctx, repository.Viewer{All: true}, id)
	if err != nil {
		return dto.Task{}, err
	}
	return newTask(p, t), nil
}

func (s *TaskService) notifyMoved(ctx context.Context, tx *repository.Store, p auth.Principal, t *ent.Task, status string, assignee *uuid.UUID) error {
	to := []uuid.UUID{t.Edges.Project.ManagerID}
	if assignee != nil {
		to = append(to, *assignee)
	}
	return notify(ctx, tx, p, to, repository.NotificationInput{Kind: "task_status",
		Message: fmt.Sprintf("%s moved “%s” to %s", p.Name, t.Title, words(status)), ProjectID: &t.ProjectID, TaskID: &t.ID})
}

// SetStatus moves a task. Owners may do this without the right to edit tasks.
func (s *TaskService) SetStatus(ctx context.Context, p auth.Principal, id uuid.UUID, status string) (dto.Task, error) {
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		t, err := visibleTask(ctx, tx, p, id)
		if err != nil {
			return err
		}
		if !mayMove(p, t) {
			return apperr.Forbidden("Only the assigned person or the project manager can move this task")
		}
		if string(t.Status) == status {
			return nil
		}
		if err := tx.Tasks.SetStatus(ctx, t, status); err != nil {
			return err
		}
		if err := s.notifyMoved(ctx, tx, p, t, status, t.AssigneeID); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"task.status_changed", "task", &id, &t.ProjectID,
			fmt.Sprintf("Moved task %s from %s to %s", t.Title, words(string(t.Status)), words(status))})
	})
	if err != nil {
		return dto.Task{}, err
	}
	return s.Get(ctx, p, id)
}

// Delete removes a task with its comments and files.
func (s *TaskService) Delete(ctx context.Context, p auth.Principal, id uuid.UUID) error {
	var keys []string
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		t, err := visibleTask(ctx, tx, p, id)
		if err != nil {
			return err
		}
		if !mayIn(p, t.Edges.Project, auth.TaskDelete) {
			return apperr.Forbidden("You do not have permission to delete this task")
		}
		if keys, err = tx.Attachments.KeysOfTask(ctx, id); err != nil {
			return err
		}
		if err := tx.Tasks.Delete(ctx, id); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"task.deleted", "task", &id, &t.ProjectID, "Deleted task " + t.Title})
	})
	if err != nil {
		return err
	}
	s.removeFiles(s.files, keys)
	return nil
}
