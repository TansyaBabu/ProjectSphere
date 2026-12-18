package storage

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestSaveOpenDelete(t *testing.T) {
	l, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tenant := uuid.New()
	s, err := l.Save(tenant, strings.NewReader("hello"), 5)
	if err != nil || s.Size != 5 || !strings.HasPrefix(s.Key, tenant.String()+"/") {
		t.Fatalf("save: %+v %v", s, err)
	}
	if s.SHA256 != "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824" {
		t.Errorf("wrong checksum %s", s.SHA256)
	}
	f, err := l.Open(s.Key)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(f)
	_ = f.Close()
	if string(body) != "hello" {
		t.Errorf("read back %q", body)
	}
	if err := l.Delete(s.Key); err != nil {
		t.Error(err)
	}
	if err := l.Delete(s.Key); err != nil {
		t.Error("deleting twice should be fine:", err)
	}
}

func TestLimitLeavesNothingBehind(t *testing.T) {
	root := t.TempDir()
	l, _ := NewLocal(root)
	tenant := uuid.New()
	if _, err := l.Save(tenant, strings.NewReader("123456"), 5); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("got %v", err)
	}
	if left, _ := os.ReadDir(filepath.Join(root, tenant.String())); len(left) != 0 {
		t.Error("partial file was kept")
	}
}

func TestKeyCannotLeaveRoot(t *testing.T) {
	l, _ := NewLocal(t.TempDir())
	if _, err := l.Open("../secret"); err == nil || errors.Is(err, os.ErrNotExist) {
		t.Errorf("got %v", err)
	}
}
