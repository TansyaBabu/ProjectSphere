package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/apperr"
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/storage"
)

// CollaborationService handles comments and files. Both inherit the visibility
// of their task: whoever cannot see the task cannot reach them either.
type CollaborationService struct {
	base
	tasks    *TaskService
	files    *storage.Local
	platform *PlatformService
}

func mayRemove(p auth.Principal, t *ent.Task, owner uuid.UUID) bool {
	return owner == p.UserID || mayIn(p, t.Edges.Project, auth.TaskEdit)
}

func newComment(p auth.Principal, t *ent.Task, c *ent.Comment) dto.Comment {
	return dto.Comment{ID: c.ID, Body: c.Body, Author: dto.NewUserRef(c.Edges.Author), CanDelete: mayRemove(p, t, c.AuthorID), CreatedAt: c.CreatedAt}
}

// Comments lists the discussion of a task.
func (s *CollaborationService) Comments(ctx context.Context, p auth.Principal, taskID uuid.UUID, page repository.Page) (dto.List[dto.Comment], error) {
	out := dto.List[dto.Comment]{Page: page.Number, PageSize: page.Size}
	t, err := visibleTask(ctx, s.store, p, taskID)
	if err != nil {
		return out, err
	}
	rows, total, err := s.store.Comments.List(ctx, taskID, page)
	out.Items, out.Total = dto.Map(rows, func(c *ent.Comment) dto.Comment { return newComment(p, t, c) }), total
	return out, err
}

// AddComment posts a comment and alerts the owner, the manager and earlier commenters.
func (s *CollaborationService) AddComment(ctx context.Context, p auth.Principal, taskID uuid.UUID, body string) (dto.Comment, error) {
	var out dto.Comment
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		t, err := visibleTask(ctx, tx, p, taskID)
		if err != nil {
			return err
		}
		if !p.Can(auth.CommentCreate) {
			return apperr.Forbidden("You do not have permission to comment")
		}
		to, err := tx.Comments.Authors(ctx, taskID)
		if err != nil {
			return err
		}
		c, err := tx.Comments.Create(ctx, taskID, p.UserID, body)
		if err != nil {
			return err
		}
		if c, err = tx.Comments.Get(ctx, c.ID); err != nil {
			return err
		}
		out = newComment(p, t, c)
		to = append(to, t.Edges.Project.ManagerID)
		if t.AssigneeID != nil {
			to = append(to, *t.AssigneeID)
		}
		if err := notify(ctx, tx, p, to, repository.NotificationInput{Kind: "comment",
			Message: fmt.Sprintf("%s commented on “%s”", p.Name, t.Title), ProjectID: &t.ProjectID, TaskID: &taskID}); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"comment.created", "comment", &c.ID, &t.ProjectID, "Commented on " + t.Title})
	})
	return out, err
}

// DeleteComment removes a comment.
func (s *CollaborationService) DeleteComment(ctx context.Context, p auth.Principal, id uuid.UUID) error {
	return s.store.Tx(ctx, func(tx *repository.Store) error {
		c, err := tx.Comments.Get(ctx, id)
		if err != nil {
			return found(err, "Comment")
		}
		t, err := tx.Tasks.Get(ctx, viewer(p), c.TaskID)
		if err != nil {
			return found(err, "Comment")
		}
		if !mayRemove(p, t, c.AuthorID) {
			return apperr.Forbidden("Only the author or the project manager can delete this comment")
		}
		if err := tx.Comments.Delete(ctx, id); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"comment.deleted", "comment", &id, &t.ProjectID, "Deleted a comment on " + t.Title})
	})
}

// fileTypes lists accepted extensions with the content types their bytes may be
// detected as. Formats without a signature are detected as plain text.
var fileTypes = map[string][]string{
	".pdf": {"application/pdf"}, ".png": {"image/png"}, ".jpg": {"image/jpeg"}, ".jpeg": {"image/jpeg"},
	".gif": {"image/gif"}, ".webp": {"image/webp"}, ".zip": {"application/zip"},
	".docx": {"application/zip"}, ".xlsx": {"application/zip"}, ".pptx": {"application/zip"},
	".txt": {"text/plain"}, ".md": {"text/plain"}, ".csv": {"text/plain"}, ".json": {"text/plain"},
}

var contentTypes = map[string]string{
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".md":   "text/markdown; charset=utf-8", ".csv": "text/csv; charset=utf-8", ".json": "application/json",
}

// CleanFileName keeps the last path part without control characters.
func CleanFileName(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, `\`, "/"))
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`"<>|:*?`, r) {
			return -1
		}
		return r
	}, name))
	if r := []rune(name); len(r) > 150 {
		ext := filepath.Ext(name)
		name = string(r[:150-len([]rune(ext))]) + ext
	}
	if name == "" || name == "." || name == "/" {
		return ""
	}
	return name
}

// DetectType checks the extension and that the first bytes agree with it.
func DetectType(name string, head []byte) (string, error) {
	ext := strings.ToLower(filepath.Ext(name))
	allowed, ok := fileTypes[ext]
	if !ok {
		return "", apperr.Unsupported("This file type is not accepted. Use PDF, Office, image, text, CSV, JSON or ZIP files")
	}
	detected := http.DetectContentType(head)
	for _, a := range allowed {
		if strings.HasPrefix(detected, a) {
			if t, ok := contentTypes[ext]; ok {
				return t, nil
			}
			return detected, nil
		}
	}
	return "", apperr.Unsupported("The content of this file does not match its extension")
}

func newAttachment(p auth.Principal, t *ent.Task, a *ent.Attachment) dto.Attachment {
	return dto.Attachment{ID: a.ID, FileName: a.FileName, ContentType: a.ContentType, SizeBytes: a.SizeBytes, SHA256: a.Sha256,
		Uploader: dto.NewUserRef(a.Edges.Uploader), CanDelete: mayRemove(p, t, a.UploadedBy), CreatedAt: a.CreatedAt}
}

// Attachments lists the files of a task.
func (s *CollaborationService) Attachments(ctx context.Context, p auth.Principal, taskID uuid.UUID) ([]dto.Attachment, error) {
	t, err := visibleTask(ctx, s.store, p, taskID)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.Attachments.List(ctx, taskID)
	return dto.Map(rows, func(a *ent.Attachment) dto.Attachment { return newAttachment(p, t, a) }), err
}

// MayUpload checks visibility and permission before any byte is read.
func (s *CollaborationService) MayUpload(ctx context.Context, p auth.Principal, taskID uuid.UUID) (limit int64, err error) {
	if _, err := visibleTask(ctx, s.store, p, taskID); err != nil {
		return 0, err
	}
	if !p.Can(auth.AttachmentUpload) {
		return 0, apperr.Forbidden("You do not have permission to upload files")
	}
	settings, err := s.platform.Settings(ctx)
	return int64(settings.MaxUploadMB) << 20, err
}

// Upload stores a file and its metadata. The stored file is removed again if the metadata cannot be saved.
func (s *CollaborationService) Upload(ctx context.Context, p auth.Principal, taskID uuid.UUID, name string, r io.Reader) (dto.Attachment, error) {
	var out dto.Attachment
	limit, err := s.MayUpload(ctx, p, taskID)
	if err != nil {
		return out, err
	}
	if name = CleanFileName(name); name == "" {
		return out, apperr.Field("file", "The file needs a name")
	}
	head := make([]byte, 512)
	n, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return out, err
	}
	if n == 0 {
		return out, apperr.Field("file", "The file is empty")
	}
	contentType, err := DetectType(name, head[:n])
	if err != nil {
		return out, err
	}
	saved, err := s.files.Save(p.TenantID, io.MultiReader(bytes.NewReader(head[:n]), r), limit)
	if errors.Is(err, storage.ErrTooLarge) {
		return out, apperr.TooLarge(fmt.Sprintf("Files can be up to %d MB", limit>>20))
	}
	if err != nil {
		return out, err
	}
	err = s.store.Tx(ctx, func(tx *repository.Store) error {
		t, err := visibleTask(ctx, tx, p, taskID)
		if err != nil {
			return err
		}
		a, err := tx.Attachments.Create(ctx, taskID, p.UserID, repository.AttachmentInput{FileName: name, StorageKey: saved.Key,
			ContentType: contentType, SHA256: saved.SHA256, Size: saved.Size})
		if err != nil {
			return err
		}
		if a, err = tx.Attachments.Get(ctx, a.ID); err != nil {
			return err
		}
		out = newAttachment(p, t, a)
		to := []uuid.UUID{t.Edges.Project.ManagerID}
		if t.AssigneeID != nil {
			to = append(to, *t.AssigneeID)
		}
		if err := notify(ctx, tx, p, to, repository.NotificationInput{Kind: "attachment",
			Message: fmt.Sprintf("%s uploaded %s to “%s”", p.Name, name, t.Title), ProjectID: &t.ProjectID, TaskID: &taskID}); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"attachment.uploaded", "attachment", &a.ID, &t.ProjectID, "Uploaded " + name + " to " + t.Title})
	})
	if err != nil {
		s.removeFiles(s.files, []string{saved.Key})
		return dto.Attachment{}, err
	}
	return out, nil
}

func (s *CollaborationService) attachment(ctx context.Context, st *repository.Store, p auth.Principal, id uuid.UUID) (*ent.Attachment, *ent.Task, error) {
	a, err := st.Attachments.Get(ctx, id)
	if err != nil {
		return nil, nil, found(err, "File")
	}
	t, err := st.Tasks.Get(ctx, viewer(p), a.TaskID)
	return a, t, found(err, "File")
}

// Download opens a file if its task is visible to the caller.
func (s *CollaborationService) Download(ctx context.Context, p auth.Principal, id uuid.UUID) (*ent.Attachment, *os.File, error) {
	a, _, err := s.attachment(ctx, s.store, p, id)
	if err != nil {
		return nil, nil, err
	}
	f, err := s.files.Open(a.StorageKey)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, apperr.NotFound("File")
	}
	return a, f, err
}

// DeleteAttachment removes a file.
func (s *CollaborationService) DeleteAttachment(ctx context.Context, p auth.Principal, id uuid.UUID) error {
	var key string
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		a, t, err := s.attachment(ctx, tx, p, id)
		if err != nil {
			return err
		}
		if !mayRemove(p, t, a.UploadedBy) {
			return apperr.Forbidden("Only the uploader or the project manager can delete this file")
		}
		key = a.StorageKey
		if err := tx.Attachments.Delete(ctx, id); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"attachment.deleted", "attachment", &id, &t.ProjectID, "Deleted " + a.FileName + " from " + t.Title})
	})
	if err != nil {
		return err
	}
	s.removeFiles(s.files, []string{key})
	return nil
}
