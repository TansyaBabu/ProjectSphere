package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/aurex/projectsphere/backend/internal/database"
	"github.com/aurex/projectsphere/backend/internal/docs"
)

func TestHealth(t *testing.T) {
	if r := send("GET", "/health", "", nil); r.status != 200 || r.str("database") != "up" {
		t.Errorf("%d %s", r.status, r.raw)
	}
}

func TestLoginRedirectsByRole(t *testing.T) {
	o := newOrg(t)
	for email, want := range map[string]string{root.email: "/admin/dashboard", o.admin.email: "/app/dashboard", o.member.email: "/app/dashboard"} {
		r := send("POST", "/api/v1/auth/login", "", body{"email": strings.ToUpper(email), "password": password})
		if r.str("redirect") != want {
			t.Errorf("%s goes to %q, want %q", email, r.str("redirect"), want)
		}
		if strings.Contains(string(r.raw), "password") || strings.Contains(string(r.raw), "$2a$") {
			t.Errorf("response contains password data: %s", r.raw)
		}
	}
}

func TestLoginFailures(t *testing.T) {
	o := newOrg(t)
	wrong := send("POST", "/api/v1/auth/login", "", body{"email": o.member.email, "password": "Wrong@1234"})
	unknown := send("POST", "/api/v1/auth/login", "", body{"email": "nobody@" + o.slug + ".test", "password": password})
	if wrong.status != 401 || unknown.status != 401 || wrong.str("error.message") != unknown.str("error.message") {
		t.Errorf("wrong password and unknown email must look the same: %s / %s", wrong.raw, unknown.raw)
	}
	var last response
	for range 6 {
		last = send("POST", "/api/v1/auth/login", "", body{"email": "guess@" + o.slug + ".test", "password": "Wrong@1234"})
	}
	if last.status != 429 {
		t.Errorf("guessing is not limited: %d", last.status)
	}
}

func TestSessionsEnd(t *testing.T) {
	o := newOrg(t)
	call(t, "POST", "/auth/logout", o.outsider, nil, 204)
	call(t, "GET", "/auth/me", o.outsider, nil, 401)

	second, err := signIn(o.member.email, password)
	if err != nil {
		t.Fatal(err)
	}
	call(t, "POST", "/auth/change-password", second, body{"current_password": "Wrong@1234", "new_password": "Other@1234"}, 422)
	call(t, "POST", "/auth/change-password", second, body{"current_password": password, "new_password": "Other@1234"}, 204)
	call(t, "GET", "/auth/me", o.member, nil, 401)
	call(t, "GET", "/auth/me", second, nil, 200)

	call(t, "PATCH", "/users/"+o.member.id+"/status", o.admin, body{"active": false}, 200)
	call(t, "GET", "/auth/me", second, nil, 401)
	if r := send("POST", "/api/v1/auth/login", "", body{"email": o.member.email, "password": "Other@1234"}); r.status != 403 {
		t.Errorf("deactivated user signs in: %d", r.status)
	}
}

func TestTenantDeactivation(t *testing.T) {
	o := newOrg(t)
	call(t, "PATCH", "/admin/tenants/"+o.id+"/status", root, body{"active": false}, 200)
	call(t, "GET", "/projects", o.admin, nil, 401)
	if r := send("POST", "/api/v1/auth/login", "", body{"email": o.admin.email, "password": password}); r.status != 403 {
		t.Errorf("login to a deactivated organization: %d", r.status)
	}
	call(t, "PATCH", "/admin/tenants/"+o.id+"/status", root, body{"active": true}, 200)
	if _, err := signIn(o.admin.email, password); err != nil {
		t.Error(err)
	}
}

func TestTenantRegistration(t *testing.T) {
	o := newOrg(t)
	in := func(email string) body {
		return body{"name": "Org " + o.slug, "contact_name": "C", "contact_email": "c@c.test", "admin_name": "A", "admin_email": email, "admin_password": password}
	}
	r := call(t, "POST", "/admin/tenants", root, in("first@"+o.slug+".test"), 201)
	if r.str("slug") != "org-"+o.slug {
		t.Errorf("slug from name: %s", r.str("slug"))
	}
	r = call(t, "POST", "/admin/tenants", root, in("second@"+o.slug+".test"), 201)
	if r.str("slug") != "org-"+o.slug+"-2" {
		t.Errorf("second slug must differ: %s", r.str("slug"))
	}
	before := call(t, "GET", "/admin/tenants?page_size=1", root, nil, 200).str("total")
	taken := call(t, "POST", "/admin/tenants", root, in(o.admin.email), 422)
	if taken.str("error.fields.admin_email") == "" {
		t.Errorf("no field message: %s", taken.raw)
	}
	if after := call(t, "GET", "/admin/tenants?page_size=1", root, nil, 200).str("total"); after != before {
		t.Error("a failed registration left a tenant behind")
	}
	list := call(t, "GET", "/admin/tenants?search="+o.slug+"&sort=name&order=asc", root, nil, 200)
	if list.str("total") != "3" || fmt.Sprint(list.items()[0]["user_count"]) != "1" && fmt.Sprint(list.items()[0]["user_count"]) != "4" {
		t.Errorf("tenant list: %s", list.raw)
	}
}

// The main workflow of the specification, from project to finished task.
func TestProjectWorkflow(t *testing.T) {
	o := newOrg(t)
	soon, late := time.Now().UTC().AddDate(0, 0, 7).Format("2006-01-02"), time.Now().UTC().AddDate(0, 0, -2).Format("2006-01-02")
	p := project("Launch", "LAUNCH")
	p["start_date"], p["end_date"] = late, soon
	pid := call(t, "POST", "/projects", o.pm, p, 201).str("id")
	tk := task(pid, "Write plan", o.member.id)
	call(t, "POST", "/tasks", o.pm, tk, 422) // not a member yet
	call(t, "POST", "/projects/"+pid+"/members", o.pm, body{"user_id": o.member.id}, 201)
	call(t, "POST", "/projects/"+pid+"/members", o.pm, body{"user_id": o.member.id}, 409)
	tk["due_date"], tk["priority"] = late, "high"
	created := call(t, "POST", "/tasks", o.pm, tk, 201)
	tid := created.str("id")
	if created.str("overdue") != "true" {
		t.Error("a task due in the past is overdue")
	}
	alerts := call(t, "GET", "/notifications?unread=true", o.member, nil, 200)
	if !strings.Contains(string(alerts.raw), "assigned you “Write plan”") {
		t.Errorf("no assignment alert: %s", alerts.raw)
	}
	if n := call(t, "GET", "/dashboard", o.member, nil, 200); n.str("overdue_tasks") != "1" || n.str("my_open_tasks") != "2" {
		t.Errorf("member dashboard: %s", n.raw)
	}
	call(t, "DELETE", "/projects/"+pid+"/members/"+o.member.id, o.pm, nil, 409) // has an open task

	call(t, "PATCH", "/tasks/"+tid+"/status", o.member, body{"status": "in_review"}, 200)
	call(t, "POST", "/tasks/"+tid+"/comments", o.member, body{"body": "  Ready for review  "}, 201)
	upload(t, tid, o.member, "plan.txt", "the plan", 201)
	if r := call(t, "GET", "/tasks/"+tid+"/comments", o.pm, nil, 200); r.items()[0]["body"] != "Ready for review" {
		t.Errorf("comment: %s", r.raw)
	}
	if r := call(t, "GET", "/notifications/unread-count", o.pm, nil, 200); r.str("unread") != "3" {
		t.Errorf("the manager should have 3 alerts (status, comment, file): %s", r.raw)
	}
	call(t, "POST", "/notifications/read-all", o.pm, nil, 204)
	if r := call(t, "GET", "/notifications/unread-count", o.pm, nil, 200); r.str("unread") != "0" {
		t.Errorf("read-all: %s", r.raw)
	}
	done := call(t, "PATCH", "/tasks/"+tid+"/status", o.member, body{"status": "done"}, 200)
	if done.str("completed_at") == "" || done.str("overdue") != "false" {
		t.Errorf("done task: %s", done.raw)
	}
	if r := call(t, "GET", "/projects/"+pid, o.pm, nil, 200); r.str("progress") != "100" {
		t.Errorf("progress: %s", r.raw)
	}
	reopened := call(t, "PATCH", "/tasks/"+tid+"/status", o.pm, body{"status": "todo"}, 200)
	if reopened.str("completed_at") != "" {
		t.Error("a reopened task keeps its completion time")
	}
	history := call(t, "GET", "/audit-logs?search=Write+plan&page_size=100", o.admin, nil, 200)
	for _, action := range []string{"task.created", "task.status_changed", "comment.created", "attachment.uploaded"} {
		if !strings.Contains(string(history.raw), action) {
			t.Errorf("history lacks %s", action)
		}
	}
	p["status"] = "completed"
	call(t, "PUT", "/projects/"+pid, o.pm, p, 200)
	call(t, "POST", "/tasks", o.pm, task(pid, "Too late", ""), 409)
	call(t, "DELETE", "/projects/"+pid, o.pm, nil, 204)
	call(t, "GET", "/tasks/"+tid, o.admin, nil, 404)
}

func TestFiles(t *testing.T) {
	o := newOrg(t)
	up := upload(t, o.task, o.member, "../../notes \"1\".txt", "hello file", 201)
	if up.str("file_name") != "notes 1.txt" || up.str("size_bytes") != "10" || strings.Contains(string(up.raw), "storage") {
		t.Errorf("upload: %s", up.raw)
	}
	path := "/attachments/" + up.str("id")
	got := call(t, "GET", path+"/download", o.pm, nil, 200)
	if string(got.raw) != "hello file" || !strings.HasPrefix(got.header.Get("Content-Disposition"), "attachment") || got.header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("download: %q %v", got.raw, got.header)
	}
	call(t, "GET", path+"/download", o.outsider, nil, 404)
	upload(t, o.task, o.member, "page.html", "<html>", 415)
	upload(t, o.task, o.member, "fake.pdf", "not a pdf", 415)
	upload(t, o.task, o.member, "empty.txt", "", 422)
	call(t, "PUT", "/admin/settings", root, body{"platform_name": "PS", "support_email": "s@s.test", "max_upload_mb": 1, "session_hours": 8}, 200)
	upload(t, o.task, o.member, "big.txt", strings.Repeat("x", 1<<20+1), 413)
	upload(t, o.task, o.member, "fits.txt", strings.Repeat("x", 1<<20), 201)
	call(t, "DELETE", path, o.member, nil, 204)
	call(t, "GET", path+"/download", o.member, nil, 404)
}

func TestPermissionChangesApplyAtOnce(t *testing.T) {
	o, other := newOrg(t), newOrg(t)
	in := task(o.project, "From member", "")
	call(t, "POST", "/tasks", o.member, in, 403)
	second := call(t, "POST", "/tasks", o.pm, task(o.project, "Not mine", ""), 201).str("id")
	call(t, "GET", "/tasks/"+second, o.member, nil, 404)
	set := body{"roles": body{"team_member": body{"task.create": true, "task.view_all": true, "comment.create": false}}}
	call(t, "PUT", "/organization/permissions", o.admin, set, 200)
	call(t, "POST", "/tasks", o.member, in, 201)
	call(t, "GET", "/tasks/"+second, o.member, nil, 200)
	call(t, "POST", "/tasks/"+o.task+"/comments", o.member, body{"body": "x"}, 403)
	call(t, "POST", "/tasks", o.outsider, in, 404)                             // still not in the project
	call(t, "POST", "/tasks", other.member, task(other.project, "x", ""), 403) // another tenant is unaffected
	call(t, "PUT", "/organization/permissions", o.admin, body{"roles": body{"org_admin": body{}}}, 422)
	call(t, "PUT", "/organization/permissions", o.admin, body{"roles": body{"team_member": body{"root": true}}}, 422)
}

func TestUserRules(t *testing.T) {
	o := newOrg(t)
	call(t, "PATCH", "/users/"+o.admin.id+"/status", o.admin, body{"active": false}, 409)
	call(t, "PATCH", "/users/"+o.pm.id+"/status", o.admin, body{"active": false}, 409) // manages an open project
	call(t, "PUT", "/users/"+o.pm.id, o.admin, body{"name": "P", "email": o.pm.email, "role": "team_member"}, 409)
	dup := call(t, "POST", "/users", o.admin, body{"name": "D", "email": strings.ToUpper(o.member.email), "role": "team_member", "password": password}, 422)
	if dup.str("error.fields.email") == "" {
		t.Errorf("duplicate email: %s", dup.raw)
	}
	call(t, "POST", "/users/"+o.member.id+"/reset-password", o.admin, body{"password": "Fresh@1234"}, 204)
	call(t, "GET", "/auth/me", o.member, nil, 401)
	if _, err := signIn(o.member.email, "Fresh@1234"); err != nil {
		t.Error(err)
	}
}

func TestValidation(t *testing.T) {
	o := newOrg(t)
	r := call(t, "POST", "/projects", o.pm, body{"name": "", "code": "9!", "status": "maybe", "priority": "high"}, 422)
	for _, f := range []string{"name", "code", "status"} {
		if r.str("error.fields."+f) == "" {
			t.Errorf("no message for %s: %s", f, r.raw)
		}
	}
	p := project("Dates", "DATES")
	p["start_date"], p["end_date"] = "2026-05-02", "2026-05-01"
	call(t, "POST", "/projects", o.pm, p, 422)
	p["end_date"] = "2026-02-30"
	call(t, "POST", "/projects", o.pm, p, 400)
	call(t, "POST", "/projects", o.pm, project("Again", "alpha"), 422) // code in use, ignoring case
	call(t, "POST", "/projects", o.pm, "{not json", 400)
	call(t, "POST", "/projects", o.pm, nil, 400)
	for _, path := range []string{"/tasks?page=0", "/tasks?page_size=101", "/tasks?sort=password", "/tasks?status=x", "/tasks?project_id=1", "/tasks/not-a-uuid"} {
		call(t, "GET", path, o.pm, nil, 400)
	}
	if r := send("GET", "/api/v1/nothing", "", nil); r.status != 404 {
		t.Errorf("unknown path: %d", r.status)
	}
	if r := send("PUT", "/api/v1/auth/login", "", nil); r.status != 405 {
		t.Errorf("wrong method: %d", r.status)
	}
}

func TestSearchFilterSortAndPages(t *testing.T) {
	o := newOrg(t)
	for i, prio := range []string{"low", "critical", "medium", "high"} {
		in := task(o.project, fmt.Sprintf("Sorted %d", i), "")
		in["priority"] = prio
		if i == 0 {
			in["title"] = "Sorted 100%_done"
		}
		call(t, "POST", "/tasks", o.pm, in, 201)
	}
	get := func(q string) []string {
		var out []string
		for _, i := range call(t, "GET", "/tasks?"+q, o.pm, nil, 200).items() {
			out = append(out, i["priority"].(string))
		}
		return out
	}
	if got := fmt.Sprint(get("search=sorted&sort=priority&order=desc")); got != "[critical high medium low]" {
		t.Errorf("priority order: %s", got)
	}
	first, second := get("search=sorted&sort=priority&order=asc&page_size=3"), get("search=sorted&sort=priority&order=asc&page_size=3&page=2")
	if fmt.Sprint(first, second) != "[low medium high] [critical]" {
		t.Errorf("pages: %v %v", first, second)
	}
	if got := get("search=" + url.QueryEscape("%_")); len(got) != 1 {
		t.Errorf("wildcards must be searched literally: %v", got)
	}
	if got := get("priority=critical&unassigned=true"); len(got) != 1 {
		t.Errorf("filters: %v", got)
	}
	if got := call(t, "GET", "/tasks?assignee_id=me", o.member, nil, 200).items(); len(got) != 1 {
		t.Errorf("my tasks: %v", got)
	}
}

func TestEveryRouteIsDocumented(t *testing.T) {
	raw, err := docs.OpenAPI()
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	documented := map[string]bool{}
	for path, ops := range doc.Paths {
		for method := range ops {
			documented[strings.ToUpper(method)+" "+path] = true
		}
	}
	for _, r := range server.Router.Routes() {
		if strings.HasPrefix(r.Path, "/swagger") {
			continue
		}
		path := strings.TrimPrefix(r.Path, "/api/v1")
		for _, p := range []string{"id", "userId"} {
			path = strings.ReplaceAll(path+"/", ":"+p+"/", "{"+p+"}/")
			path = strings.TrimSuffix(path, "/")
		}
		if !documented[r.Method+" "+path] {
			t.Errorf("%s %s is not in openapi.yaml", r.Method, path)
		}
	}
	if r := send("GET", "/swagger/", "", nil); r.status != 200 {
		t.Errorf("Swagger UI: %d", r.status)
	}
}

var extraConstraint = regexp.MustCompile(`^ALTER TABLE "\w+" (DROP CONSTRAINT "\w+"(, )?)+;$`)

// The SQL migrations and the Ent schema must describe the same tables, columns,
// indexes and foreign keys. Ent would only drop the extra constraints that
// migration 0002 adds on purpose, because Ent cannot express them.
func TestMigrationsMatchEntSchema(t *testing.T) {
	var drift bytes.Buffer
	if err := client.Schema.WriteTo(context.Background(), &drift); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(drift.String()), "\n") {
		if line = strings.TrimSpace(line); line != "" && !extraConstraint.MatchString(line) {
			t.Errorf("Ent would still change the database: %s", line)
		}
	}
}

func TestMigrationsCanBeReverted(t *testing.T) {
	ctx := context.Background()
	raw := os.Getenv("TEST_DATABASE_URL")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", "revert_check")
	u.RawQuery = q.Encode()
	if _, err := db.Exec(`CREATE SCHEMA IF NOT EXISTS revert_check`); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = db.Exec(`DROP SCHEMA revert_check CASCADE`) }()
	side, sideClient, err := database.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sideClient.Close() }()
	up, err := database.MigrateUp(ctx, side)
	if err != nil || len(up) < 2 {
		t.Fatalf("up: %v %v", up, err)
	}
	for range up {
		if _, err := database.MigrateDown(ctx, side); err != nil {
			t.Fatal(err)
		}
	}
	var left int
	if err := side.QueryRow(`SELECT count(*) FROM information_schema.tables WHERE table_schema = 'revert_check' AND table_name <> 'schema_migrations'`).Scan(&left); err != nil || left != 0 {
		t.Errorf("%d tables left after reverting: %v", left, err)
	}
	if again, err := database.MigrateUp(ctx, side); err != nil || len(again) != len(up) {
		t.Errorf("up again: %v %v", again, err)
	}
}

func TestErrorsCarryRequestID(t *testing.T) {
	r := send("GET", "/api/v1/auth/me", "", nil)
	var e struct {
		Error struct {
			RequestID string `json:"request_id"`
		}
	}
	if err := json.Unmarshal(r.raw, &e); err != nil || e.Error.RequestID == "" || e.Error.RequestID != r.header.Get("X-Request-ID") {
		t.Errorf("%s", r.raw)
	}
}
