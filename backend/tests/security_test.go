package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/tenancy"
)

var public = map[string]bool{"GET /health": true, "GET /swagger/*filepath": true, "HEAD /swagger/*filepath": true,
	"GET /api/v1/settings/public": true, "POST /api/v1/auth/login": true}

func fillPath(path string) string {
	return strings.NewReplacer(":id", uuid.NewString(), ":userId", uuid.NewString()).Replace(path)
}

// Every registered route is checked, so a new route without protection fails here.
func TestEveryRouteNeedsAuthentication(t *testing.T) {
	protected := 0
	for _, r := range server.Router.Routes() {
		if public[r.Method+" "+r.Path] {
			continue
		}
		protected++
		for name, token := range map[string]string{"no token": "", "bad token": "x.y.z"} {
			if got := send(r.Method, fillPath(r.Path), token, nil); got.status != 401 {
				t.Errorf("%s %s with %s: got %d, want 401", r.Method, r.Path, name, got.status)
			}
		}
	}
	if protected < 45 {
		t.Errorf("only %d protected routes found", protected)
	}
}

// Super admins get no tenant data, and tenant users no platform data, on any route.
func TestPlatformAndTenantAreasAreSeparate(t *testing.T) {
	o := newOrg(t)
	for _, r := range server.Router.Routes() {
		key := r.Method + " " + r.Path
		if public[key] || strings.Contains(r.Path, "/auth/") {
			continue
		}
		who := []user{root}
		if strings.Contains(r.Path, "/admin/") {
			who = []user{o.admin, o.pm, o.member}
		}
		for _, u := range who {
			if got := send(r.Method, fillPath(r.Path), u.token, nil); got.status != 403 {
				t.Errorf("%s as %s: got %d, want 403", key, u.email, got.status)
			}
		}
	}
}

func TestRoleMatrix(t *testing.T) {
	o := newOrg(t)
	other := call(t, "POST", "/projects", o.admin, project("Admin only", "ADMINP"), 201).str("id")
	hidden := call(t, "POST", "/tasks", o.admin, task(other, "Hidden", ""), 201).str("id")
	edit := task("", "Renamed", o.member.id)
	tests := []struct {
		name, method, path          string
		in                          any
		admin, pm, member, outsider int
	}{
		{"list users", "GET", "/users", nil, 200, 200, 403, 403},
		{"add user", "POST", "/users", body{}, 422, 403, 403, 403},
		{"edit organization", "PUT", "/organization", body{}, 422, 403, 403, 403},
		{"read permissions", "GET", "/organization/permissions", nil, 200, 403, 403, 403},
		{"grant support access", "POST", "/organization/support-access", body{}, 422, 403, 403, 403},
		{"deactivate user", "PATCH", "/users/" + o.outsider.id + "/status", body{"active": true}, 200, 403, 403, 403},
		{"see own project", "GET", "/projects/" + o.project, nil, 200, 200, 200, 404},
		{"see project of others", "GET", "/projects/" + other, nil, 200, 404, 404, 404},
		{"edit project", "PUT", "/projects/" + o.project, project("Alpha", "ALPHA"), 200, 200, 403, 404},
		{"edit project of others", "PUT", "/projects/" + other, project("Admin only", "ADMINP"), 200, 404, 404, 404},
		{"see task", "GET", "/tasks/" + o.task, nil, 200, 200, 200, 404},
		{"see task of others", "GET", "/tasks/" + hidden, nil, 200, 404, 404, 404},
		{"edit task", "PUT", "/tasks/" + o.task, edit, 200, 200, 403, 404},
		{"move task", "PATCH", "/tasks/" + o.task + "/status", body{"status": "in_progress"}, 200, 200, 200, 404},
		{"comment", "POST", "/tasks/" + o.task + "/comments", body{"body": "Hi"}, 201, 201, 201, 404},
		{"list comments", "GET", "/tasks/" + o.task + "/comments", nil, 200, 200, 200, 404},
		{"list files", "GET", "/tasks/" + o.task + "/attachments", nil, 200, 200, 200, 404},
		{"read history", "GET", "/audit-logs", nil, 200, 200, 403, 403},
		{"dashboard", "GET", "/dashboard", nil, 200, 200, 200, 200},
		{"create project", "POST", "/projects", body{}, 422, 422, 422, 422},
		{"create valid project", "POST", "/projects", project("By member", "BYM"), 201, 422, 403, 403},
		{"create task", "POST", "/tasks", task(o.project, "New", ""), 201, 201, 403, 404},
		{"delete task", "DELETE", "/tasks/" + o.task, nil, 0, 204, 403, 404},
		{"delete project", "DELETE", "/projects/" + o.project, nil, 0, 204, 403, 404},
	}
	for _, c := range tests {
		// The weakest role goes first, so a delete by a stronger one does not hide a hole.
		for _, r := range []struct {
			u    user
			want int
		}{{o.outsider, c.outsider}, {o.member, c.member}, {o.admin, c.admin}, {o.pm, c.pm}} {
			if r.want == 0 {
				continue
			}
			if got := send(c.method, "/api/v1"+c.path, r.u.token, c.in); got.status != r.want {
				t.Errorf("%s as %s: got %d, want %d: %s", c.name, r.u.email, got.status, r.want, got.raw)
			}
		}
	}
}

// Tenant A's admin, the strongest role A has, tries every record of tenant B by its real id.
func TestRecordsOfAnotherTenantAnswer404(t *testing.T) {
	a, b := newOrg(t), newOrg(t)
	comment := call(t, "POST", "/tasks/"+b.task+"/comments", b.member, body{"body": "secret remark"}, 201).str("id")
	file := upload(t, b.task, b.member, "secret.txt", "secret content", 201).str("id")
	alert := call(t, "GET", "/notifications", b.member, nil, 200).items()[0]["id"].(string)
	attacks := []struct {
		method, path string
		in           any
	}{
		{"GET", "/users/" + b.member.id, nil},
		{"PUT", "/users/" + b.member.id, body{"name": "X", "email": "x@x.test", "role": "team_member"}},
		{"PATCH", "/users/" + b.member.id + "/status", body{"active": false}},
		{"POST", "/users/" + b.member.id + "/reset-password", body{"password": password}},
		{"GET", "/projects/" + b.project, nil},
		{"PUT", "/projects/" + b.project, project("Mine", "MINE")},
		{"DELETE", "/projects/" + b.project, nil},
		{"POST", "/projects/" + b.project + "/members", body{"user_id": a.member.id}},
		{"DELETE", "/projects/" + b.project + "/members/" + b.member.id, nil},
		{"POST", "/tasks", task(b.project, "Planted", "")},
		{"GET", "/tasks/" + b.task, nil},
		{"PUT", "/tasks/" + b.task, task("", "Mine", "")},
		{"PATCH", "/tasks/" + b.task + "/status", body{"status": "done"}},
		{"DELETE", "/tasks/" + b.task, nil},
		{"GET", "/tasks/" + b.task + "/comments", nil},
		{"POST", "/tasks/" + b.task + "/comments", body{"body": "hi"}},
		{"GET", "/tasks/" + b.task + "/attachments", nil},
		{"DELETE", "/comments/" + comment, nil},
		{"GET", "/attachments/" + file + "/download", nil},
		{"DELETE", "/attachments/" + file, nil},
		{"PATCH", "/notifications/" + alert + "/read", nil},
	}
	for _, x := range attacks {
		got := send(x.method, "/api/v1"+x.path, a.admin.token, x.in)
		if got.status != 404 {
			t.Errorf("%s %s: got %d, want 404: %s", x.method, x.path, got.status, got.raw)
		}
		if strings.Contains(string(got.raw), "secret") || strings.Contains(string(got.raw), b.slug) {
			t.Errorf("%s %s leaks data: %s", x.method, x.path, got.raw)
		}
	}
	upload(t, b.task, a.admin, "plant.txt", "x", 404)
	// Nothing in B changed.
	if got := call(t, "GET", "/tasks/"+b.task, b.admin, nil, 200); got.str("title") != "Task "+b.slug || got.str("status") != "todo" {
		t.Errorf("task of the other tenant changed: %s", got.raw)
	}
}

func TestListsNeverMixTenants(t *testing.T) {
	a, b := newOrg(t), newOrg(t)
	for _, path := range []string{"/users?page_size=100", "/users?search=" + b.slug, "/projects?page_size=100", "/projects?search=" + b.slug,
		"/tasks?page_size=100", "/tasks?search=" + b.slug, "/tasks?project_id=" + b.project, "/tasks?assignee_id=" + b.member.id,
		"/audit-logs?page_size=100", "/audit-logs?actor_id=" + b.admin.id, "/notifications", "/dashboard", "/organization", "/auth/me"} {
		got := call(t, "GET", path, a.admin, nil, 200)
		for _, marker := range []string{b.slug, b.id, b.project, b.task, b.member.id} {
			if strings.Contains(string(got.raw), marker) {
				t.Errorf("%s shows data of another tenant (%s)", path, marker)
			}
		}
	}
	if n := len(call(t, "GET", "/projects", b.admin, nil, 200).items()); n != 1 {
		t.Errorf("control: tenant B should see its own project, got %d", n)
	}
}

func TestReferencesToAnotherTenantAreRefused(t *testing.T) {
	a, b := newOrg(t), newOrg(t)
	p := project("Alpha", "ALPHA")
	p["manager_id"] = b.pm.id
	call(t, "PUT", "/projects/"+a.project, a.admin, p, 422)
	call(t, "POST", "/projects/"+a.project+"/members", a.admin, body{"user_id": b.member.id}, 422)
	call(t, "POST", "/tasks", a.admin, task(a.project, "T", b.member.id), 422)
	call(t, "PUT", "/tasks/"+a.task, a.admin, task("", "T", b.member.id), 422)
}

func TestClientCannotChooseTenant(t *testing.T) {
	a, b := newOrg(t), newOrg(t)
	for _, in := range []body{
		{"email": a.admin.email, "password": password, "tenant_id": b.id},
	} {
		if got := send("POST", "/api/v1/auth/login", "", in); got.status != 400 {
			t.Errorf("login with a tenant_id: got %d", got.status)
		}
	}
	p := project("Planted", "PLANT")
	p["tenant_id"] = b.id
	call(t, "POST", "/projects", a.admin, p, 400)
	got := send("GET", "/api/v1/organization?tenant_id="+b.id, a.admin.token, nil, "X-Tenant-ID", b.id)
	if got.str("id") != a.id {
		t.Errorf("header or query changed the tenant: %s", got.raw)
	}
}

func TestRoleCannotBeRaised(t *testing.T) {
	o := newOrg(t)
	call(t, "PUT", "/auth/me", o.member, body{"name": "M", "role": "org_admin"}, 400)
	call(t, "POST", "/users", o.admin, body{"name": "S", "email": "s@" + o.slug + ".test", "role": "super_admin", "password": password}, 422)
	call(t, "PUT", "/users/"+o.admin.id, o.admin, body{"name": "A", "email": o.admin.email, "role": "team_member"}, 409)
}

func TestSupportAccessMustBeAuthorized(t *testing.T) {
	o := newOrg(t)
	path := "/admin/tenants/" + o.id + "/support-view"
	call(t, "GET", path, root, nil, 403)
	call(t, "POST", "/organization/support-access", o.admin, body{"reason": "Help with a report", "hours": 2}, 201)
	if got := call(t, "GET", path, root, nil, 200); !strings.Contains(string(got.raw), "Alpha "+o.slug) {
		t.Errorf("support view lacks the project: %s", got.raw)
	}
	if got := call(t, "GET", "/audit-logs?search=support.viewed", o.admin, nil, 200); got.str("total") != "1" {
		t.Errorf("the visit is missing from the organization's history: %s", got.raw)
	}
	call(t, "GET", "/projects", root, nil, 403) // the grant opens the support view only
	call(t, "DELETE", "/organization/support-access", o.admin, nil, 204)
	call(t, "GET", path, root, nil, 403)

	call(t, "POST", "/organization/support-access", o.admin, body{"reason": "Second time", "hours": 1}, 201)
	if _, err := db.Exec(`UPDATE support_grants SET expires_at = now() - interval '1 minute' WHERE tenant_id = $1`, o.id); err != nil {
		t.Fatal(err)
	}
	call(t, "GET", path, root, nil, 403)
}

// The database layer must refuse unsafe access even if a handler forgets a check.
func TestDatabaseLayerFailsClosed(t *testing.T) {
	a, b := newOrg(t), newOrg(t)
	ctx := context.Background()
	if _, err := client.Project.Query().All(ctx); !errors.Is(err, tenancy.ErrNoScope) {
		t.Errorf("query without scope: %v", err)
	}
	if _, err := client.Project.Query().All(tenancy.WithTenant(ctx, uuid.Nil)); !errors.Is(err, tenancy.ErrNoScope) {
		t.Errorf("query with an empty tenant: %v", err)
	}
	if _, err := client.Task.Query().Count(tenancy.WithPlatform(ctx)); !errors.Is(err, tenancy.ErrForbidden) {
		t.Errorf("platform query of tenant data: %v", err)
	}
	inA, idB, projectB := tenancy.WithTenant(ctx, uuid.MustParse(a.id)), uuid.MustParse(b.id), uuid.MustParse(b.project)
	if _, err := client.Project.Get(inA, projectB); !ent.IsNotFound(err) {
		t.Errorf("read across tenants: %v", err)
	}
	if err := client.Project.UpdateOneID(projectB).SetName("stolen").Exec(inA); !ent.IsNotFound(err) {
		t.Errorf("update across tenants: %v", err)
	}
	if err := client.Project.DeleteOneID(projectB).Exec(inA); !ent.IsNotFound(err) {
		t.Errorf("delete across tenants: %v", err)
	}
	if n, err := client.Project.Update().SetName("stolen").Save(inA); err != nil || n != 1 {
		t.Errorf("bulk update should touch only A's one project: %d %v", n, err)
	}
	if err := client.Comment.Create().SetTenantID(idB).SetTaskID(uuid.MustParse(b.task)).SetAuthorID(uuid.MustParse(a.admin.id)).
		SetBody("x").Exec(inA); !errors.Is(err, tenancy.ErrForbidden) {
		t.Errorf("create for another tenant: %v", err)
	}
	if err := client.Tenant.UpdateOneID(idB).SetName("stolen").Exec(inA); !ent.IsNotFound(err) {
		t.Errorf("update of another organization: %v", err)
	}
	// Composite foreign keys: A's task cannot point at B's project or B's person, even in raw SQL.
	for _, q := range []string{
		`UPDATE tasks SET project_id = '` + b.project + `' WHERE id = '` + a.task + `'`,
		`UPDATE tasks SET assignee_id = '` + b.member.id + `' WHERE id = '` + a.task + `'`,
		`UPDATE projects SET manager_id = '` + b.pm.id + `' WHERE id = '` + a.project + `'`,
	} {
		if _, err := db.Exec(q); err == nil || !strings.Contains(err.Error(), "same_tenant_fk") {
			t.Errorf("the database accepted %s: %v", q, err)
		}
	}
}
