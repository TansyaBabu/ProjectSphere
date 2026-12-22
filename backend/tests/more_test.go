package tests

import (
	"context"
	"io"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aurex/projectsphere/backend/internal/app"
	"github.com/aurex/projectsphere/backend/internal/config"
	"github.com/aurex/projectsphere/backend/internal/database"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/seed"
)

// The demo data goes through the same services as the API, so loading it checks
// those rules once more. It runs in its own schema to leave the other tests alone.
func TestDemoDataLoadsOnce(t *testing.T) {
	ctx := context.Background()
	u, err := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", "seed_check")
	u.RawQuery = q.Encode()
	if _, err := db.Exec(`DROP SCHEMA IF EXISTS seed_check CASCADE; CREATE SCHEMA seed_check`); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = db.Exec(`DROP SCHEMA seed_check CASCADE`) }()
	side, sideClient, err := database.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sideClient.Close() }()
	if _, err := database.MigrateUp(ctx, side); err != nil {
		t.Fatal(err)
	}
	demo, err := app.New(config.Config{Env: "test", JWTSecret: strings.Repeat("seed-secret-", 4), UploadDir: t.TempDir(), LoginAttempts: 50},
		side, sideClient, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	for range 2 { // the second run must change nothing
		if err := seed.Run(ctx, demo, log); err != nil {
			t.Fatal(err)
		}
	}
	count := func(query string) (n int) {
		if err := side.QueryRow(query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for query, want := range map[string]int{
		`SELECT count(*) FROM tenants`:                             3,
		`SELECT count(*) FROM tenants WHERE status = 'inactive'`:   1,
		`SELECT count(*) FROM users WHERE role = 'super_admin'`:    1,
		`SELECT count(*) FROM users WHERE tenant_id IS NOT NULL`:   12,
		`SELECT count(*) FROM projects`:                            5,
		`SELECT count(*) FROM projects WHERE status = 'completed'`: 1,
		`SELECT count(*) FROM attachments`:                         1,
	} {
		if got := count(query); got != want {
			t.Errorf("%s: got %d, want %d", query, got, want)
		}
	}
	if n := count(`SELECT count(*) FROM tasks`); n < 15 {
		t.Errorf("only %d demo tasks", n)
	}
	if n := count(`SELECT count(*) FROM comments`); n < 5 {
		t.Errorf("only %d demo comments", n)
	}
	// Every demo account signs in with the documented password, except the inactive organization.
	for _, email := range []string{seed.AdminEmail, "anita@meridian.test", "rohan@meridian.test", "karthik@meridian.test", "daniel@lakeview.test"} {
		if _, err := demo.Services.Auth.Login(ctx, loginOf(email), "127.0.0.1", "test"); err != nil {
			t.Errorf("%s: %v", email, err)
		}
	}
	if _, err := demo.Services.Auth.Login(ctx, loginOf("hannah@kestrel.test"), "127.0.0.1", "test"); err == nil {
		t.Error("the inactive organization signs in")
	}
}

func TestPlatformPages(t *testing.T) {
	o := newOrg(t)
	dash := call(t, "GET", "/admin/dashboard", root, nil, 200)
	if dash.str("tenants") == "0" || dash.str("users") == "0" || dash.str("projects") == "0" {
		t.Errorf("dashboard totals: %s", dash.raw)
	}
	if strings.Contains(string(dash.raw), "Task "+o.slug) {
		t.Error("the platform dashboard shows a tenant's task")
	}
	got := call(t, "GET", "/admin/tenants/"+o.id, root, nil, 200)
	if got.str("slug") != o.slug || got.str("user_count") != "4" || got.str("support_open") != "false" {
		t.Errorf("tenant: %s", got.raw)
	}
	edit := body{"name": "Renamed " + o.slug, "contact_name": "New Contact", "contact_email": "NEW@" + o.slug + ".test",
		"contact_phone": "+91 20 1234 5678", "address": "1 Road", "website": "https://example.test"}
	if r := call(t, "PUT", "/admin/tenants/"+o.id, root, edit, 200); r.str("contact_email") != "new@"+o.slug+".test" || r.str("slug") != o.slug {
		t.Errorf("update: %s", r.raw)
	}
	call(t, "GET", "/admin/tenants/00000000-0000-0000-0000-000000000000", root, nil, 404)
	call(t, "PUT", "/admin/tenants/"+o.id, root, body{"name": ""}, 422)

	settings := call(t, "GET", "/admin/settings", root, nil, 200)
	if settings.str("platform_name") == "" || settings.str("session_hours") == "" {
		t.Errorf("settings: %s", settings.raw)
	}
	public := send("GET", "/api/v1/settings/public", "", nil)
	if public.status != 200 || public.str("platform_name") == "" || strings.Contains(string(public.raw), "session_hours") {
		t.Errorf("public settings: %d %s", public.status, public.raw)
	}
	logs := call(t, "GET", "/admin/audit-logs?entity_type=tenant&search="+url.QueryEscape("Renamed "+o.slug), root, nil, 200)
	if logs.str("total") != "1" {
		t.Errorf("the tenant edit is missing from the platform history: %s", logs.raw)
	}
}

func TestOwnProfileAndOrganization(t *testing.T) {
	o := newOrg(t)
	me := call(t, "PUT", "/auth/me", o.member, body{"name": "  Mia Member  ", "job_title": "Designer", "phone": "+91 98 7654 3210"}, 200)
	if me.str("name") != "Mia Member" || me.str("job_title") != "Designer" || me.str("email") != o.member.email {
		t.Errorf("profile: %s", me.raw)
	}
	call(t, "PUT", "/auth/me", o.member, body{"name": "Mia", "phone": "call me"}, 422)
	if r := call(t, "GET", "/auth/me", o.member, nil, 200); r.str("organization.slug") != o.slug {
		t.Errorf("me: %s", r.raw)
	}

	org := body{"name": "Own name " + o.slug, "contact_name": "Owner", "contact_email": "own@" + o.slug + ".test"}
	if r := call(t, "PUT", "/organization", o.admin, org, 200); r.str("name") != "Own name "+o.slug {
		t.Errorf("organization: %s", r.raw)
	}
	if r := call(t, "GET", "/organization", o.member, nil, 200); r.str("name") != "Own name "+o.slug {
		t.Errorf("members read their organization: %s", r.raw)
	}
	if r := call(t, "GET", "/organization/support-access", o.admin, nil, 200); r.str("active") != "false" {
		t.Errorf("support access: %s", r.raw)
	}
	call(t, "POST", "/organization/support-access", o.admin, body{"reason": "Needs help", "hours": 2}, 201)
	if r := call(t, "GET", "/organization/support-access", o.admin, nil, 200); r.str("active") != "true" || r.str("reason") != "Needs help" {
		t.Errorf("support access: %s", r.raw)
	}
	if r := call(t, "GET", "/organization/permissions", o.admin, nil, 200); !strings.Contains(string(r.raw), `"task.view_all"`) {
		t.Errorf("permissions: %s", r.raw)
	}
}

func TestMembersCommentsAndHistoryFilters(t *testing.T) {
	o := newOrg(t)
	// A member without open tasks can be removed; one who is not a member cannot.
	call(t, "POST", "/projects/"+o.project+"/members", o.pm, body{"user_id": o.outsider.id}, 201)
	call(t, "DELETE", "/projects/"+o.project+"/members/"+o.outsider.id, o.pm, nil, 204)
	call(t, "DELETE", "/projects/"+o.project+"/members/"+o.outsider.id, o.pm, nil, 404)
	call(t, "GET", "/projects/"+o.project, o.outsider, nil, 404)

	mine := call(t, "POST", "/tasks/"+o.task+"/comments", o.member, body{"body": "From the member"}, 201).str("id")
	theirs := call(t, "POST", "/tasks/"+o.task+"/comments", o.pm, body{"body": "From the manager"}, 201).str("id")
	call(t, "DELETE", "/comments/"+theirs, o.member, nil, 403) // only the author or the manager
	call(t, "DELETE", "/comments/"+mine, o.member, nil, 204)
	call(t, "DELETE", "/comments/"+theirs, o.pm, nil, 204)
	call(t, "DELETE", "/comments/"+theirs, o.pm, nil, 404)
	if r := call(t, "GET", "/tasks/"+o.task+"/comments", o.pm, nil, 200); r.str("total") != "0" {
		t.Errorf("comments left: %s", r.raw)
	}

	today := time.Now().UTC().Format("2006-01-02")
	tomorrow := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")
	if r := call(t, "GET", "/audit-logs?entity_type=comment&from="+today+"&to="+today, o.admin, nil, 200); r.str("total") != "4" {
		t.Errorf("comments today: %s", r.raw)
	}
	if r := call(t, "GET", "/audit-logs?from="+tomorrow, o.admin, nil, 200); r.str("total") != "0" {
		t.Errorf("nothing happened tomorrow: %s", r.raw)
	}
	if r := call(t, "GET", "/audit-logs?actor_id="+o.member.id+"&entity_type=comment", o.admin, nil, 200); r.str("total") != "2" {
		t.Errorf("the member's comment events: %s", r.raw)
	}
	call(t, "GET", "/audit-logs?from=31-12-2026", o.admin, nil, 400)
	call(t, "GET", "/audit-logs?search="+strings.Repeat("x", 101), o.admin, nil, 400)
}

func TestValidationMessages(t *testing.T) {
	o := newOrg(t)
	r := call(t, "POST", "/admin/tenants", root, body{"name": strings.Repeat("n", 121), "contact_name": "C", "contact_email": "not-an-email",
		"contact_phone": "phone", "website": "example.test", "slug": "Bad Slug", "admin_name": "A", "admin_email": "a@a.test", "admin_password": "short"}, 422)
	for field, want := range map[string]string{
		"name": "at most 120", "contact_email": "valid email", "contact_phone": "valid phone", "website": "http",
		"slug": "lower-case", "admin_password": "8 characters",
	} {
		if got := r.str("error.fields." + field); !strings.Contains(got, want) {
			t.Errorf("%s: %q does not mention %q", field, got, want)
		}
	}
	s := call(t, "PUT", "/admin/settings", root, body{"platform_name": "P", "support_email": "s@s.test", "max_upload_mb": 99, "session_hours": -1}, 422)
	if !strings.Contains(s.str("error.fields.max_upload_mb"), "50 or less") || !strings.Contains(s.str("error.fields.session_hours"), "1 or more") {
		t.Errorf("number limits: %s", s.raw)
	}
	u := call(t, "POST", "/users", o.admin, body{"name": "X", "email": "x@" + o.slug + ".test", "role": "boss", "password": "alllowercase1"}, 422)
	if !strings.Contains(u.str("error.fields.role"), "Choose one of") || !strings.Contains(u.str("error.fields.password"), "upper-case") {
		t.Errorf("role and password: %s", u.raw)
	}
	c := call(t, "POST", "/projects", o.pm, body{"name": "N", "code": "A", "status": "active", "priority": "low"}, 422)
	if !strings.Contains(c.str("error.fields.code"), "at least 2") {
		t.Errorf("code: %s", c.raw)
	}
	call(t, "POST", "/projects", o.pm, body{"name": 5}, 400)
	call(t, "PATCH", "/users/"+o.member.id+"/status", o.admin, body{}, 422)
}

func loginOf(email string) dto.LoginRequest {
	return dto.LoginRequest{Email: email, Password: seed.Password}
}
