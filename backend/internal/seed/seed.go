// Package seed adds demo organizations through the same services the API uses,
// so demo data obeys every rule and leaves a real activity history.
package seed

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/internal/app"
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/services"
	"github.com/aurex/projectsphere/backend/internal/tenancy"
)

// Password is shared by every demo account.
const Password = "Demo@1234"

// AdminEmail signs in to the platform area.
const AdminEmail = "admin@projectsphere.test"

type person struct{ name, email, role, title string }

type task struct {
	title, description, status, priority, owner string
	due                                         int // days from today
	comments                                    []string
}

type project struct {
	name, code, description, status, priority, manager string
	start, end                                         int
	members                                            []string
	tasks                                              []task
}

type org struct {
	tenant   dto.TenantRequest
	people   []person // the first one is the organization admin
	projects []project
	inactive bool
}

type seeder struct {
	svc *services.Services
	ctx context.Context
}

func day(offset int) *dto.Date { return &dto.Date{Time: services.Today().AddDate(0, 0, offset)} }

// Run adds the demo data once. It does nothing when organizations already exist.
func Run(ctx context.Context, a *app.App, log *slog.Logger) error {
	s := seeder{svc: a.Services, ctx: ctx}
	if _, err := a.Services.Auth.EnsureSuperAdmin(ctx, "Platform Admin", AdminEmail, Password); err != nil {
		return err
	}
	admin := auth.Principal{Role: auth.RoleSuperAdmin, Name: "Platform Admin"}
	platform := tenancy.WithPlatform(ctx)
	existing, err := a.Services.Platform.Tenants(platform, repository.TenantFilter{Page: repository.Page{Number: 1, Size: 1}})
	if err != nil {
		return err
	}
	if existing.Total > 0 {
		log.Info("organizations already exist, demo data skipped")
		return nil
	}
	for _, o := range organizations {
		t, err := a.Services.Platform.CreateTenant(platform, admin, dto.CreateTenantRequest{TenantRequest: o.tenant,
			AdminName: o.people[0].name, AdminEmail: o.people[0].email, AdminPassword: Password})
		if err != nil {
			return err
		}
		if err := s.fill(o); err != nil {
			return err
		}
		if o.inactive {
			if _, err := a.Services.Platform.SetTenantStatus(platform, admin, t.ID, false); err != nil {
				return err
			}
		}
		log.Info("added organization", "name", t.Name)
	}
	return nil
}

type actor struct {
	ctx context.Context
	p   auth.Principal
}

func (s seeder) signIn(email string) (actor, error) {
	in, err := s.svc.Auth.Login(s.ctx, dto.LoginRequest{Email: email, Password: Password}, "127.0.0.1", "seed")
	if err != nil {
		return actor{}, err
	}
	p, scoped, err := s.svc.Auth.Authenticate(s.ctx, in.Token, "127.0.0.1")
	return actor{scoped, p}, err
}

func (s seeder) fill(o org) error {
	as := map[string]actor{}
	boss, err := s.signIn(o.people[0].email)
	if err != nil {
		return err
	}
	as[o.people[0].name] = boss
	for _, u := range o.people[1:] {
		if _, err := s.svc.Users.Create(boss.ctx, boss.p, dto.CreateUserRequest{Password: Password,
			UserRequest: dto.UserRequest{Name: u.name, Email: u.email, Role: u.role, JobTitle: u.title}}); err != nil {
			return err
		}
		if as[u.name], err = s.signIn(u.email); err != nil {
			return err
		}
	}
	for _, pr := range o.projects {
		if err := s.project(as, pr); err != nil {
			return err
		}
	}
	return nil
}

func (s seeder) project(as map[string]actor, pr project) error {
	m := as[pr.manager]
	in := dto.ProjectRequest{Name: pr.name, Code: pr.code, Description: pr.description, Status: "active",
		Priority: pr.priority, StartDate: day(pr.start), EndDate: day(pr.end)}
	created, err := s.svc.Projects.Create(m.ctx, m.p, in)
	if err != nil {
		return err
	}
	for _, name := range pr.members {
		if _, err := s.svc.Projects.AddMember(m.ctx, m.p, created.ID, as[name].p.UserID); err != nil {
			return err
		}
	}
	for _, t := range pr.tasks {
		if err := s.task(as, m, created.ID, t); err != nil {
			return err
		}
	}
	if pr.status != "active" {
		in.Status = pr.status
		_, err = s.svc.Projects.Update(m.ctx, m.p, created.ID, in)
	}
	return err
}

func (s seeder) task(as map[string]actor, m actor, projectID uuid.UUID, t task) error {
	in := dto.CreateTaskRequest{ProjectID: projectID.String(), TaskRequest: dto.TaskRequest{Title: t.title,
		Description: t.description, Status: "todo", Priority: t.priority, DueDate: day(t.due)}}
	who := m
	if t.owner != "" {
		who = as[t.owner]
		owner := who.p.UserID.String()
		in.AssigneeID = &owner
	}
	created, err := s.svc.Tasks.Create(m.ctx, m.p, in)
	if err != nil {
		return err
	}
	if t.status != "todo" {
		if _, err := s.svc.Tasks.SetStatus(who.ctx, who.p, created.ID, t.status); err != nil {
			return err
		}
	}
	for i, body := range t.comments {
		from := who
		if i%2 == 1 {
			from = m
		}
		if _, err := s.svc.Collaboration.AddComment(from.ctx, from.p, created.ID, body); err != nil {
			return err
		}
		if i == 0 && t.status == "in_review" {
			note := "Review notes for: " + t.title + "\nPrepared " + time.Now().UTC().Format("2006-01-02") + "\n\n" + t.description + "\n"
			if _, err := s.svc.Collaboration.Upload(from.ctx, from.p, created.ID, "review-notes.txt", strings.NewReader(note)); err != nil {
				return err
			}
		}
	}
	return nil
}
