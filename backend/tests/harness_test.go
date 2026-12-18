// Package tests runs the assembled API against a real PostgreSQL database.
//
// Set TEST_DATABASE_URL to a database whose name ends in "_test". Its contents
// are erased. Without the variable these tests are skipped.
package tests

import (
	"bytes"
	"context"
	stdsql "database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/app"
	"github.com/aurex/projectsphere/backend/internal/config"
	"github.com/aurex/projectsphere/backend/internal/database"
)

const password = "Test@12345"

var (
	db      *stdsql.DB
	client  *ent.Client
	server  *app.App
	root    user // the super admin
	counter atomic.Int64
)

func TestMain(m *testing.M) { os.Exit(run(m)) }

func run(m *testing.M) int {
	raw := os.Getenv("TEST_DATABASE_URL")
	if raw == "" {
		fmt.Println("TEST_DATABASE_URL is not set: integration tests skipped")
		return 0
	}
	u, err := url.Parse(raw)
	check(err)
	if !strings.HasSuffix(u.Path, "_test") {
		check(fmt.Errorf("refusing to erase %q: the database name must end in _test", u.Path))
	}
	ctx := context.Background()
	db, client, err = database.Open(ctx, raw)
	check(err)
	defer func() { _ = client.Close() }()
	_, err = db.ExecContext(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public`)
	check(err)
	_, err = database.MigrateUp(ctx, db)
	check(err)
	dir, err := os.MkdirTemp("", "projectsphere-test")
	check(err)
	defer func() { _ = os.RemoveAll(dir) }()
	server, err = app.New(config.Config{Env: "test", JWTSecret: strings.Repeat("test-secret-", 4), UploadDir: dir, LoginAttempts: 5},
		db, client, slog.New(slog.NewTextHandler(io.Discard, nil)))
	check(err)
	_, err = server.Services.Auth.EnsureSuperAdmin(ctx, "Root", "root@platform.test", password)
	check(err)
	root, err = signIn("root@platform.test", password)
	check(err)
	return m.Run()
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

type body = map[string]any

type user struct{ id, email, token string }

type response struct {
	status int
	raw    []byte
	header http.Header
}

func (r response) json() body {
	var b body
	_ = json.Unmarshal(r.raw, &b)
	return b
}

// str reads a nested value, for example "error.code".
func (r response) str(path string) string {
	var cur any = r.json()
	for _, k := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return ""
		}
		cur = m[k]
	}
	if cur == nil {
		return ""
	}
	return fmt.Sprint(cur)
}

func (r response) items() []body {
	var out []body
	list, _ := r.json()["items"].([]any)
	for _, i := range list {
		out = append(out, i.(map[string]any))
	}
	return out
}

func send(method, path, token string, in any, headers ...string) response {
	var rd io.Reader
	if s, ok := in.(string); ok {
		rd = strings.NewReader(s)
	} else if in != nil {
		b, _ := json.Marshal(in)
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rd)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	server.Router.ServeHTTP(w, req)
	return response{w.Code, w.Body.Bytes(), w.Header()}
}

// call sends a request to /api/v1 and fails the test on an unexpected status.
func call(t *testing.T, method, path string, as user, in any, want int) response {
	t.Helper()
	r := send(method, "/api/v1"+path, as.token, in)
	if r.status != want {
		t.Fatalf("%s %s as %q: got %d, want %d: %s", method, path, as.email, r.status, want, r.raw)
	}
	return r
}

func upload(t *testing.T, taskID string, as user, name, content string, want int) response {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(part, content)
	_ = w.Close()
	r := send("POST", "/api/v1/tasks/"+taskID+"/attachments", as.token, buf.String(), "Content-Type", w.FormDataContentType())
	if r.status != want {
		t.Fatalf("upload %s: got %d, want %d: %s", name, r.status, want, r.raw)
	}
	return r
}

func signIn(email, pass string) (user, error) {
	r := send("POST", "/api/v1/auth/login", "", body{"email": email, "password": pass})
	if r.status != 200 {
		return user{}, fmt.Errorf("login %s: %d %s", email, r.status, r.raw)
	}
	return user{r.str("user.id"), email, r.str("token")}, nil
}

// org is an organization with one person per role, plus one project and task.
type org struct {
	id, slug                    string
	admin, pm, member, outsider user
	project, task               string
}

func newOrg(t *testing.T) org {
	t.Helper()
	n := counter.Add(1)
	slug := fmt.Sprintf("org-%d", n)
	mail := func(who string) string { return who + "@" + slug + ".test" }
	created := call(t, "POST", "/admin/tenants", root, body{"name": "Org " + slug, "slug": slug, "contact_name": "C", "contact_email": mail("c"),
		"admin_name": "Admin " + slug, "admin_email": mail("admin"), "admin_password": password}, 201)
	o := org{id: created.str("id"), slug: slug}
	login := func(email string) user {
		u, err := signIn(email, password)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	o.admin = login(mail("admin"))
	add := func(who, role string) user {
		call(t, "POST", "/users", o.admin, body{"name": who + " " + slug, "email": mail(who), "role": role, "password": password}, 201)
		return login(mail(who))
	}
	o.pm, o.member, o.outsider = add("pm", "project_manager"), add("member", "team_member"), add("outsider", "team_member")
	o.project = call(t, "POST", "/projects", o.pm, project("Alpha "+slug, "ALPHA"), 201).str("id")
	call(t, "POST", "/projects/"+o.project+"/members", o.pm, body{"user_id": o.member.id}, 201)
	o.task = call(t, "POST", "/tasks", o.pm, task(o.project, "Task "+slug, o.member.id), 201).str("id")
	return o
}

func project(name, code string) body {
	return body{"name": name, "code": code, "status": "active", "priority": "medium"}
}

func task(projectID, title, assignee string) body {
	b := body{"title": title, "status": "todo", "priority": "medium"}
	if projectID != "" {
		b["project_id"] = projectID
	}
	if assignee != "" {
		b["assignee_id"] = assignee
	}
	return b
}
