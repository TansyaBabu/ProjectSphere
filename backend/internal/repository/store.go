// Package repository is the only place that builds Ent queries. Methods take a
// context that already carries a tenancy.Scope; tenant filters are added by the
// Ent interceptors, and the visibility filters here narrow results further to
// what one user may see.
package repository

import (
	"context"
	"fmt"

	"github.com/aurex/projectsphere/backend/ent"
)

// Store groups the repositories over one Ent client (or one transaction).
type Store struct {
	client *ent.Client

	Tenants       *TenantRepo
	Users         *UserRepo
	Sessions      *SessionRepo
	Permissions   *PermissionRepo
	Support       *SupportRepo
	Projects      *ProjectRepo
	Tasks         *TaskRepo
	Comments      *CommentRepo
	Attachments   *AttachmentRepo
	Notifications *NotificationRepo
	Audit         *AuditRepo
	Settings      *SettingRepo
}

// New builds a Store.
func New(c *ent.Client) *Store {
	return &Store{
		client:        c,
		Tenants:       &TenantRepo{c},
		Users:         &UserRepo{c},
		Sessions:      &SessionRepo{c},
		Permissions:   &PermissionRepo{c},
		Support:       &SupportRepo{c},
		Projects:      &ProjectRepo{c},
		Tasks:         &TaskRepo{c},
		Comments:      &CommentRepo{c},
		Attachments:   &AttachmentRepo{c},
		Notifications: &NotificationRepo{c},
		Audit:         &AuditRepo{c},
		Settings:      &SettingRepo{c},
	}
}

// Tx runs fn in a transaction. An error or panic rolls everything back.
func (s *Store) Tx(ctx context.Context, fn func(*Store) error) error {
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if v := recover(); v != nil {
			_ = tx.Rollback()
			panic(v)
		}
	}()
	if err := fn(New(tx.Client())); err != nil {
		if rerr := tx.Rollback(); rerr != nil {
			return fmt.Errorf("%w (rollback: %v)", err, rerr)
		}
		return err
	}
	return tx.Commit()
}

// Page selects one page of a list.
type Page struct {
	Number int
	Size   int
	Sort   string
	Desc   bool
}

func (p Page) offset() int { return (p.Number - 1) * p.Size }
