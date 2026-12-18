package services

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/auth"
)

func principal(role string, id uuid.UUID, extra ...auth.Permission) auth.Principal {
	p := auth.Principal{UserID: id, Role: role, Permissions: auth.DefaultPermissions(role)}
	for _, e := range extra {
		p.Permissions[e] = true
	}
	return p
}

func TestMayIn(t *testing.T) {
	manager, member, outsider := uuid.New(), uuid.New(), uuid.New()
	pr := &ent.Project{ManagerID: manager}
	pr.Edges.Members = []*ent.ProjectMember{{UserID: member}}
	cases := []struct {
		name string
		p    auth.Principal
		perm auth.Permission
		want bool
	}{
		{"admin anywhere", principal(auth.RoleOrgAdmin, outsider), auth.ProjectDelete, true},
		{"manager of the project", principal(auth.RoleProjectManager, manager), auth.TaskEdit, true},
		{"manager who is only a member", principal(auth.RoleProjectManager, member), auth.TaskEdit, false},
		{"manager of another project", principal(auth.RoleProjectManager, outsider), auth.ProjectEdit, false},
		{"member without the permission", principal(auth.RoleTeamMember, member), auth.TaskCreate, false},
		{"member given the permission", principal(auth.RoleTeamMember, member, auth.TaskCreate), auth.TaskCreate, true},
		{"outsider given the permission", principal(auth.RoleTeamMember, outsider, auth.TaskCreate), auth.TaskCreate, false},
		{"super admin", principal(auth.RoleSuperAdmin, outsider), auth.TaskEdit, false},
	}
	for _, c := range cases {
		if got := mayIn(c.p, pr, c.perm); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{"Meridian Infrastructure": "meridian-infrastructure", "  A & B  Ltd. ": "a-b-ltd",
		"पुणे": "org", strings.Repeat("x", 80): strings.Repeat("x", 50)} {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCleanFileName(t *testing.T) {
	for in, want := range map[string]string{"../../etc/passwd": "passwd", `C:\Users\me\plan.pdf`: "plan.pdf", "a\x00b\n.txt": "ab.txt",
		"..": "..", "": "", `x"y.txt`: "xy.txt"} {
		if got := CleanFileName(in); got != want {
			t.Errorf("CleanFileName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDetectType(t *testing.T) {
	pdf := []byte("%PDF-1.7 ...")
	if got, err := DetectType("a.PDF", pdf); err != nil || got != "application/pdf" {
		t.Errorf("pdf: %q %v", got, err)
	}
	for name, body := range map[string][]byte{"page.html": []byte("<html>"), "run.exe": []byte("MZ"), "noext": pdf,
		"fake.png": pdf, "fake.txt": []byte("<!DOCTYPE html><script>")} {
		if _, err := DetectType(name, body); err == nil {
			t.Errorf("%s should be refused", name)
		}
	}
}
