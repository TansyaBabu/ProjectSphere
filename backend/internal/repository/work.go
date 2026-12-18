package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/attachment"
	"github.com/aurex/projectsphere/backend/ent/comment"
	"github.com/aurex/projectsphere/backend/ent/predicate"
	"github.com/aurex/projectsphere/backend/ent/project"
	"github.com/aurex/projectsphere/backend/ent/projectmember"
	"github.com/aurex/projectsphere/backend/ent/task"
)

// Viewer says whose eyes a list is for. All skips per-user filtering (the
// tenant filter always applies). ProjectTasks widens task visibility from
// "assigned to me" to every task in the user's projects.
type Viewer struct {
	UserID       uuid.UUID
	All          bool
	ProjectTasks bool
}

func involves(userID uuid.UUID) predicate.Project {
	return project.Or(project.ManagerID(userID), project.HasMembersWith(projectmember.UserID(userID)))
}

func visibleProjects(v Viewer) []predicate.Project {
	if v.All {
		return nil
	}
	return []predicate.Project{involves(v.UserID)}
}

func visibleTasks(v Viewer) []predicate.Task {
	switch {
	case v.All:
		return nil
	case v.ProjectTasks:
		return []predicate.Task{task.Or(task.AssigneeID(v.UserID), task.HasProjectWith(involves(v.UserID)))}
	default:
		return []predicate.Task{task.AssigneeID(v.UserID)}
	}
}

// ranked orders an enum column by meaning instead of alphabetically.
func ranked(column string, desc bool, values ...string) func(*sql.Selector) {
	return func(s *sql.Selector) {
		var b strings.Builder
		fmt.Fprintf(&b, "CASE %s", s.C(column))
		for i, v := range values {
			fmt.Fprintf(&b, " WHEN '%s' THEN %d", v, i)
		}
		b.WriteString(" END")
		if desc {
			b.WriteString(" DESC")
		}
		s.OrderExpr(sql.Expr(b.String()))
	}
}

var priorities = []string{"low", "medium", "high", "critical"}

// ProjectRepo stores projects and their members.
type ProjectRepo struct{ c *ent.Client }

// ProjectFilter narrows the project list.
type ProjectFilter struct {
	Search, Status, Priority string
	ManagerID                uuid.UUID
	Page
}

// ProjectInput holds the editable fields of a project.
type ProjectInput struct {
	Name, Code, Description, Status, Priority string
	StartDate, EndDate                        *time.Time
	ManagerID                                 uuid.UUID
}

// Create adds a project.
func (r *ProjectRepo) Create(ctx context.Context, in ProjectInput, by uuid.UUID) (*ent.Project, error) {
	return r.c.Project.Create().SetName(in.Name).SetCode(in.Code).SetDescription(in.Description).
		SetStatus(project.Status(in.Status)).SetPriority(project.Priority(in.Priority)).
		SetNillableStartDate(in.StartDate).SetNillableEndDate(in.EndDate).
		SetManagerID(in.ManagerID).SetCreatedBy(by).Save(ctx)
}

// Update changes a project.
func (r *ProjectRepo) Update(ctx context.Context, id uuid.UUID, in ProjectInput) error {
	u := r.c.Project.UpdateOneID(id).SetName(in.Name).SetCode(in.Code).SetDescription(in.Description).
		SetStatus(project.Status(in.Status)).SetPriority(project.Priority(in.Priority)).SetManagerID(in.ManagerID)
	if in.StartDate != nil {
		u.SetStartDate(*in.StartDate)
	} else {
		u.ClearStartDate()
	}
	if in.EndDate != nil {
		u.SetEndDate(*in.EndDate)
	} else {
		u.ClearEndDate()
	}
	return u.Exec(ctx)
}

// Delete removes a project; tasks, comments and file records cascade.
func (r *ProjectRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.c.Project.DeleteOneID(id).Exec(ctx)
}

// Get loads a project the viewer can see, with manager and members.
func (r *ProjectRepo) Get(ctx context.Context, v Viewer, id uuid.UUID) (*ent.Project, error) {
	return r.c.Project.Query().Where(project.ID(id)).Where(visibleProjects(v)...).WithManager().
		WithMembers(func(q *ent.ProjectMemberQuery) { q.WithUser().Order(projectmember.ByCreatedAt()) }).Only(ctx)
}

// CodeTaken reports whether another project of the tenant uses the code.
func (r *ProjectRepo) CodeTaken(ctx context.Context, code string, except uuid.UUID) (bool, error) {
	return r.c.Project.Query().Where(project.Code(code), project.IDNEQ(except)).Exist(ctx)
}

// List returns one page of visible projects and the total.
func (r *ProjectRepo) List(ctx context.Context, v Viewer, f ProjectFilter) ([]*ent.Project, int, error) {
	q := r.c.Project.Query().Where(visibleProjects(v)...)
	if f.Search != "" {
		q.Where(project.Or(project.NameContainsFold(f.Search), project.CodeContainsFold(f.Search), project.DescriptionContainsFold(f.Search)))
	}
	if f.Status != "" {
		q.Where(project.StatusEQ(project.Status(f.Status)))
	}
	if f.Priority != "" {
		q.Where(project.PriorityEQ(project.Priority(f.Priority)))
	}
	if f.ManagerID != uuid.Nil {
		q.Where(project.ManagerID(f.ManagerID))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	d := direction(f.Desc)
	switch f.Sort {
	case "name":
		q.Order(project.ByName(d))
	case "code":
		q.Order(project.ByCode(d))
	case "start_date":
		q.Order(project.ByStartDate(d, sql.OrderNullsLast()))
	case "end_date":
		q.Order(project.ByEndDate(d, sql.OrderNullsLast()))
	case "priority":
		q.Order(ranked(project.FieldPriority, f.Desc, priorities...))
	case "status":
		q.Order(ranked(project.FieldStatus, f.Desc, "planning", "active", "on_hold", "completed", "cancelled"))
	default:
		q.Order(project.ByCreatedAt(d))
	}
	items, err := q.Order(project.ByID()).WithManager().WithMembers().Offset(f.offset()).Limit(f.Size).All(ctx)
	return items, total, err
}

// VisibleIDs returns the ids of every project the viewer is part of.
func (r *ProjectRepo) VisibleIDs(ctx context.Context, v Viewer) ([]uuid.UUID, error) {
	return r.c.Project.Query().Where(visibleProjects(v)...).IDs(ctx)
}

// CountByStatus returns visible project totals per status.
func (r *ProjectRepo) CountByStatus(ctx context.Context, v Viewer) (map[string]int, error) {
	var rows []struct {
		Status string
		Count  int
	}
	err := r.c.Project.Query().Where(visibleProjects(v)...).GroupBy(project.FieldStatus).Aggregate(ent.Count()).Scan(ctx, &rows)
	out := map[string]int{}
	for _, row := range rows {
		out[row.Status] = row.Count
	}
	return out, err
}

// ManagedOpen counts unfinished projects managed by a user.
func (r *ProjectRepo) ManagedOpen(ctx context.Context, userID uuid.UUID) (int, error) {
	return r.c.Project.Query().Where(project.ManagerID(userID),
		project.StatusNotIn(project.StatusCompleted, project.StatusCancelled)).Count(ctx)
}

// Count counts projects in scope.
func (r *ProjectRepo) Count(ctx context.Context) (int, error) { return r.c.Project.Query().Count(ctx) }

// AddMember adds a user to a project.
func (r *ProjectRepo) AddMember(ctx context.Context, projectID, userID uuid.UUID) error {
	return r.c.ProjectMember.Create().SetProjectID(projectID).SetUserID(userID).Exec(ctx)
}

// RemoveMember removes a user from a project and reports how many rows went.
func (r *ProjectRepo) RemoveMember(ctx context.Context, projectID, userID uuid.UUID) (int, error) {
	return r.c.ProjectMember.Delete().Where(projectmember.ProjectID(projectID), projectmember.UserID(userID)).Exec(ctx)
}

// TaskRepo stores tasks.
type TaskRepo struct{ c *ent.Client }

// TaskFilter narrows the task list.
type TaskFilter struct {
	Search, Status, Priority string
	ProjectID, AssigneeID    uuid.UUID
	Unassigned, Overdue      bool
	Today                    time.Time
	Page
}

// TaskInput holds the editable fields of a task.
type TaskInput struct {
	Title, Description, Status, Priority string
	DueDate                              *time.Time
	AssigneeID                           *uuid.UUID
}

// Create adds a task.
func (r *TaskRepo) Create(ctx context.Context, projectID uuid.UUID, in TaskInput, by uuid.UUID) (*ent.Task, error) {
	c := r.c.Task.Create().SetProjectID(projectID).SetTitle(in.Title).SetDescription(in.Description).
		SetStatus(task.Status(in.Status)).SetPriority(task.Priority(in.Priority)).
		SetNillableDueDate(in.DueDate).SetNillableAssigneeID(in.AssigneeID).SetCreatedBy(by)
	if in.Status == "done" {
		c.SetCompletedAt(time.Now())
	}
	return c.Save(ctx)
}

// Update changes a task. Completion time follows the status.
func (r *TaskRepo) Update(ctx context.Context, current *ent.Task, in TaskInput) error {
	u := r.c.Task.UpdateOneID(current.ID).SetTitle(in.Title).SetDescription(in.Description).
		SetPriority(task.Priority(in.Priority))
	if in.DueDate != nil {
		u.SetDueDate(*in.DueDate)
	} else {
		u.ClearDueDate()
	}
	if in.AssigneeID != nil {
		u.SetAssigneeID(*in.AssigneeID)
	} else {
		u.ClearAssigneeID()
	}
	return withStatus(u, current, in.Status).Exec(ctx)
}

// SetStatus moves a task to another status.
func (r *TaskRepo) SetStatus(ctx context.Context, current *ent.Task, status string) error {
	return withStatus(r.c.Task.UpdateOneID(current.ID), current, status).Exec(ctx)
}

func withStatus(u *ent.TaskUpdateOne, current *ent.Task, status string) *ent.TaskUpdateOne {
	u.SetStatus(task.Status(status))
	if status != "done" {
		u.ClearCompletedAt()
	} else if current.CompletedAt == nil {
		u.SetCompletedAt(time.Now())
	}
	return u
}

// Delete removes a task; comments and file records cascade.
func (r *TaskRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.c.Task.DeleteOneID(id).Exec(ctx)
}

// Get loads a task the viewer can see.
func (r *TaskRepo) Get(ctx context.Context, v Viewer, id uuid.UUID) (*ent.Task, error) {
	return r.c.Task.Query().Where(task.ID(id)).Where(visibleTasks(v)...).
		WithAssignee().WithCreator().WithProject(func(q *ent.ProjectQuery) { q.WithMembers() }).Only(ctx)
}

func overdue(today time.Time) predicate.Task {
	return task.And(task.DueDateLT(today), task.StatusNEQ(task.StatusDone))
}

// List returns one page of visible tasks and the total.
func (r *TaskRepo) List(ctx context.Context, v Viewer, f TaskFilter) ([]*ent.Task, int, error) {
	q := r.c.Task.Query().Where(visibleTasks(v)...)
	if f.Search != "" {
		q.Where(task.Or(task.TitleContainsFold(f.Search), task.DescriptionContainsFold(f.Search)))
	}
	if f.Status != "" {
		q.Where(task.StatusEQ(task.Status(f.Status)))
	}
	if f.Priority != "" {
		q.Where(task.PriorityEQ(task.Priority(f.Priority)))
	}
	if f.ProjectID != uuid.Nil {
		q.Where(task.ProjectID(f.ProjectID))
	}
	if f.AssigneeID != uuid.Nil {
		q.Where(task.AssigneeID(f.AssigneeID))
	}
	if f.Unassigned {
		q.Where(task.AssigneeIDIsNil())
	}
	if f.Overdue {
		q.Where(overdue(f.Today))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	d := direction(f.Desc)
	switch f.Sort {
	case "title":
		q.Order(task.ByTitle(d))
	case "due_date":
		q.Order(task.ByDueDate(d, sql.OrderNullsLast()))
	case "priority":
		q.Order(ranked(task.FieldPriority, f.Desc, priorities...))
	case "status":
		q.Order(ranked(task.FieldStatus, f.Desc, "todo", "in_progress", "in_review", "blocked", "done"))
	case "updated_at":
		q.Order(task.ByUpdatedAt(d))
	default:
		q.Order(task.ByCreatedAt(d))
	}
	items, err := q.Order(task.ByID()).WithAssignee().WithProject().Offset(f.offset()).Limit(f.Size).All(ctx)
	return items, total, err
}

// CountByStatus returns visible task totals per status.
func (r *TaskRepo) CountByStatus(ctx context.Context, v Viewer) (map[string]int, error) {
	var rows []struct {
		Status string
		Count  int
	}
	err := r.c.Task.Query().Where(visibleTasks(v)...).GroupBy(task.FieldStatus).Aggregate(ent.Count()).Scan(ctx, &rows)
	out := map[string]int{}
	for _, row := range rows {
		out[row.Status] = row.Count
	}
	return out, err
}

// CountOverdue counts visible overdue tasks.
func (r *TaskRepo) CountOverdue(ctx context.Context, v Viewer, today time.Time) (int, error) {
	return r.c.Task.Query().Where(visibleTasks(v)...).Where(overdue(today)).Count(ctx)
}

// Count counts tasks in scope.
func (r *TaskRepo) Count(ctx context.Context) (int, error) { return r.c.Task.Query().Count(ctx) }

// CountOpenFor counts unfinished tasks of a user in a project (uuid.Nil for all projects).
func (r *TaskRepo) CountOpenFor(ctx context.Context, userID, projectID uuid.UUID) (int, error) {
	q := r.c.Task.Query().Where(task.AssigneeID(userID), task.StatusNEQ(task.StatusDone))
	if projectID != uuid.Nil {
		q.Where(task.ProjectID(projectID))
	}
	return q.Count(ctx)
}

// Progress is the number of tasks in a project and how many are done.
type Progress struct{ Total, Done int }

// ProgressOf returns progress per project.
func (r *TaskRepo) ProgressOf(ctx context.Context, projects []uuid.UUID) (map[uuid.UUID]Progress, error) {
	var rows []struct {
		ProjectID uuid.UUID `json:"project_id"`
		Status    string
		Count     int
	}
	err := r.c.Task.Query().Where(task.ProjectIDIn(projects...)).
		GroupBy(task.FieldProjectID, task.FieldStatus).Aggregate(ent.Count()).Scan(ctx, &rows)
	out := map[uuid.UUID]Progress{}
	for _, row := range rows {
		p := out[row.ProjectID]
		p.Total += row.Count
		if row.Status == "done" {
			p.Done += row.Count
		}
		out[row.ProjectID] = p
	}
	return out, err
}

// CommentRepo stores task comments.
type CommentRepo struct{ c *ent.Client }

// Create adds a comment.
func (r *CommentRepo) Create(ctx context.Context, taskID, author uuid.UUID, body string) (*ent.Comment, error) {
	return r.c.Comment.Create().SetTaskID(taskID).SetAuthorID(author).SetBody(body).Save(ctx)
}

// Get loads a comment in scope.
func (r *CommentRepo) Get(ctx context.Context, id uuid.UUID) (*ent.Comment, error) {
	return r.c.Comment.Query().Where(comment.ID(id)).WithAuthor().Only(ctx)
}

// Delete removes a comment.
func (r *CommentRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.c.Comment.DeleteOneID(id).Exec(ctx)
}

// List returns the comments of a task, oldest first.
func (r *CommentRepo) List(ctx context.Context, taskID uuid.UUID, p Page) ([]*ent.Comment, int, error) {
	q := r.c.Comment.Query().Where(comment.TaskID(taskID))
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := q.WithAuthor().Order(comment.ByCreatedAt(), comment.ByID()).Offset(p.offset()).Limit(p.Size).All(ctx)
	return items, total, err
}

// Authors returns everyone who commented on a task.
func (r *CommentRepo) Authors(ctx context.Context, taskID uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := r.c.Comment.Query().Where(comment.TaskID(taskID)).Unique(true).Select(comment.FieldAuthorID).Scan(ctx, &ids)
	return ids, err
}

// AttachmentRepo stores file metadata.
type AttachmentRepo struct{ c *ent.Client }

// AttachmentInput describes an uploaded file.
type AttachmentInput struct {
	FileName, StorageKey, ContentType, SHA256 string
	Size                                      int64
}

// Create adds an attachment.
func (r *AttachmentRepo) Create(ctx context.Context, taskID, by uuid.UUID, in AttachmentInput) (*ent.Attachment, error) {
	return r.c.Attachment.Create().SetTaskID(taskID).SetUploadedBy(by).SetFileName(in.FileName).
		SetStorageKey(in.StorageKey).SetContentType(in.ContentType).SetSizeBytes(in.Size).SetSha256(in.SHA256).Save(ctx)
}

// Get loads an attachment in scope.
func (r *AttachmentRepo) Get(ctx context.Context, id uuid.UUID) (*ent.Attachment, error) {
	return r.c.Attachment.Query().Where(attachment.ID(id)).WithUploader().Only(ctx)
}

// Delete removes the metadata of a file.
func (r *AttachmentRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.c.Attachment.DeleteOneID(id).Exec(ctx)
}

// List returns the files of a task.
func (r *AttachmentRepo) List(ctx context.Context, taskID uuid.UUID) ([]*ent.Attachment, error) {
	return r.c.Attachment.Query().Where(attachment.TaskID(taskID)).WithUploader().
		Order(attachment.ByCreatedAt(sql.OrderDesc())).All(ctx)
}

// KeysOfTask returns the stored files of a task, so they can be removed with it.
func (r *AttachmentRepo) KeysOfTask(ctx context.Context, taskID uuid.UUID) ([]string, error) {
	return r.c.Attachment.Query().Where(attachment.TaskID(taskID)).Select(attachment.FieldStorageKey).Strings(ctx)
}

// KeysOfProject returns the stored files of a whole project.
func (r *AttachmentRepo) KeysOfProject(ctx context.Context, projectID uuid.UUID) ([]string, error) {
	return r.c.Attachment.Query().Where(attachment.HasTaskWith(task.ProjectID(projectID))).
		Select(attachment.FieldStorageKey).Strings(ctx)
}
