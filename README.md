# ProjectSphere

[![CI](https://github.com/TansyaBabu/ProjectSphere/actions/workflows/ci.yml/badge.svg)](https://github.com/TansyaBabu/ProjectSphere/actions/workflows/ci.yml)

A multi-tenant platform where organizations plan projects, assign tasks and follow delivery. Each organization works in its own isolated space; a platform admin registers organizations and controls which ones are active.

**Stack:** Angular 21 with TypeScript and SCSS; Go 1.24 with Gin and Ent; PostgreSQL 16

![Dashboard of an organization admin](docs/screenshots/08-dashboard-org-admin.png)

## Run it with Docker

You need Docker with Compose v2.

```bash
cp .env.example .env                  # then change the secrets in .env
docker compose up --build --detach
docker compose run --rm seed          # optional: demo organizations
```

On Windows, use `copy .env.example .env` in PowerShell. Docker Desktop must be running.

| Address | What |
| --- | --- |
| http://localhost:8080 | Application |
| http://localhost:8080/swagger/ | API documentation |
| http://localhost:8080/health | Health check |

The API applies pending migrations when it starts, and creates the first super admin from `.env`.

## Demo accounts

All use the password `Demo@1234` and the same sign-in page.

| Role | Email | Organization |
| --- | --- | --- |
| Super admin | admin@projectsphere.test | Platform |
| Organization admin | anita@meridian.test | Meridian Infrastructure |
| Project manager | rohan@meridian.test | Meridian Infrastructure |
| Team member | karthik@meridian.test | Meridian Infrastructure |
| Organization admin | daniel@lakeview.test | Lakeview Health Systems |
| Project manager | maria@lakeview.test | Lakeview Health Systems |
| Organization admin | hannah@kestrel.test | Kestrel Logistics (inactive, sign-in is refused) |

## Run it for development

You need Go 1.24 or newer, Node.js 22.12 or newer, and PostgreSQL 14 or newer.

**1. Database**

```sql
CREATE ROLE projectsphere LOGIN PASSWORD 'projectsphere';
CREATE DATABASE projectsphere OWNER projectsphere;
CREATE DATABASE projectsphere_test OWNER projectsphere;  -- only for the tests, which erase it
```

**2. Backend** on port 8080

```bash
cd backend
cp .env.example .env
go run ./cmd/projectsphere seed       # migrations and demo data
go run ./cmd/projectsphere serve
```

**3. Frontend** on port 4200, which forwards `/api` to the backend

```bash
cd frontend
npm ci
npm start
```

On Windows, use `copy` instead of `cp`. To create the database without `psql`, run the SQL above in pgAdmin's Query Tool, one statement at a time. The app then runs at http://localhost:4200, with the backend kept running in its own terminal.

Other commands of the backend: `migrate` applies pending migrations, `migrate-down` reverts the latest one.

### Backend settings

Set them as environment variables or in `backend/.env`.

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | required | PostgreSQL connection |
| `JWT_SECRET` | required | At least 32 characters |
| `APP_ENV` | `development` | `production` refuses the example secret and the demo data |
| `PORT` | `8080` | |
| `SUPER_ADMIN_NAME`, `SUPER_ADMIN_EMAIL`, `SUPER_ADMIN_PASSWORD` | none | First super admin, created once |
| `CORS_ORIGINS` | `http://localhost:4200` | Allowed origins, separated by commas |
| `TRUSTED_PROXIES` | none | Proxies whose `X-Forwarded-For` is believed |
| `UPLOAD_DIR` | `./uploads` | Where files are stored |
| `AUTO_MIGRATE` | `true` | Apply migrations at startup |
| `LOGIN_ATTEMPTS_PER_MINUTE` | `10` | Per address and email |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |

Upload limit and session length are platform settings that the super admin changes in the app.

## Tests

```bash
# Backend: unit, integration and security tests against a real database
cd backend
TEST_DATABASE_URL="postgres://projectsphere:projectsphere@localhost:5432/projectsphere_test?sslmode=disable" go test ./...

# Frontend
cd frontend
npm test
npm run test:coverage                 # report in coverage/frontend/index.html

# End to end, with the backend and its demo data running
npx playwright install chromium
npm run e2e

# Load: 100 people for 30 seconds, with the backend and its demo data running
cd backend
go run ./loadtest -users 100 -duration 30s
```

In PowerShell, set the variable first with `$env:TEST_DATABASE_URL="postgres://..."` and then run `go test ./...`.

Backend coverage of `internal/`, counting the integration tests too:

```bash
go test ./... -count=1 -coverpkg=./internal/... -coverprofile=coverage.out
go tool cover -func=coverage.out | tail -1
```

In PowerShell, put quotes around the options with a dot, `"-coverpkg=./internal/..."`, `"-coverprofile=coverage.out"` and `"-func=coverage.out"`, and use `Select-Object -Last 1` instead of `tail -1`.

Without `TEST_DATABASE_URL` the integration tests are skipped. The database name must end in `_test`, because its contents are erased. The latest results are in [docs/TEST_RESULTS.md](docs/TEST_RESULTS.md).

## Continuous integration

Every push to GitHub runs [the pipeline](.github/workflows/ci.yml) in four jobs:

| Job | What it checks |
| --- | --- |
| backend | Go formatting, generated Ent code is current, `go vet`, unit, integration and security tests against PostgreSQL |
| frontend | Angular tests with coverage limits, production build |
| e2e | Builds the Docker images, starts the app with Docker Compose, loads the demo data and runs the browser tests |
| publish | On `main`, after every other job passes: pushes the backend and frontend images to GitHub Container Registry, tagged `latest` and with the commit id |

Before pushing, run `gofmt -l .` in `backend`: it should print nothing.

## How it works

![Architecture](docs/diagrams/architecture.png)

```text
backend/
  cmd/projectsphere/     entry point: serve, migrate, migrate-down, seed
  ent/schema/            entities, tenant interceptors and hooks (the rest of ent/ is generated)
  internal/
    handlers/            routes, request binding, query parameters
    middleware/          request id, logging, errors, CORS, authentication, roles
    services/            business rules, permissions, transactions, audit, notifications
    repository/          all database queries
    dto/                 request and response bodies
    auth/                passwords, JWT, permission catalogue
    tenancy/             the tenant scope carried in the context
    database/migrations/ versioned SQL
    storage/             uploaded files
    docs/ui/             OpenAPI description and Swagger UI
  tests/                 integration and security tests
  loadtest/              simulates many people using the API
frontend/src/app/
  core/                  models, API services, session, guards, interceptors, list state
  shared/                table, dialog, form field, badges, states, notifications
  layout/                navigation frame
  features/              one folder per area, loaded on demand
```

### Tenant isolation

1. **Identity comes from the server.** The token holds a user id and a session id. Every request loads user, role, organization and permissions from the database. No request accepts a tenant id; unknown JSON fields are refused.
2. **Ent filters every query.** Authentication puts the tenant in the request context. Interceptors add `tenant_id = …` to each read, hooks add it to each update and delete, and stamp it on each create. Without a tenant in the context the query fails.
3. **PostgreSQL checks references.** Composite foreign keys such as `(tenant_id, project_id)` make it impossible for a task to point at another tenant's project or person.
4. **Answers reveal nothing.** Records of another tenant answer 404, like records that do not exist.

### Roles and permissions

| | Super admin | Organization admin | Project manager | Team member |
| --- | --- | --- | --- | --- |
| Register and deactivate organizations | yes | | | |
| Company profile, people, role permissions | | yes | reads people | |
| Projects | | all | those they manage or belong to | those they belong to |
| Create and edit tasks | | all | in projects they manage | |
| See tasks | | all | in their projects | assigned to them |
| Change task status | | all | in projects they manage, and own tasks | own tasks |
| Comment, upload files | | yes | on visible tasks | on visible tasks |
| Activity history | platform events | whole organization | own projects | |

The last two columns are defaults. Each organization admin can change them on the Organization page, and changes apply at the next request.

Super admins have no access to tenant records. An organization admin can authorize a read-only support view for 1 to 72 hours; each visit is recorded in the organization's own history.

### Security

- Passwords are hashed with bcrypt. Sign-in attempts are limited, and a wrong password and an unknown email give the same answer.
- Sessions are stored, so signing out, deactivation and password changes end tokens at once.
- Uploads are streamed, limited in size, checked against their content and stored under random names. Downloads are always attachments.
- Every change and its audit entry are saved in the same transaction.

### Known limits

- The token is in `sessionStorage`, which a script injected into the page could read. The content security policy and Angular's escaping reduce that risk; an `HttpOnly` cookie with CSRF protection would remove it.
- Files are stored on the local disk, and sign-in limits are counted per instance. Running several API instances needs shared storage and a shared counter.
- "Overdue" is judged by the UTC date.
- Notifications are fetched every 30 seconds, not pushed.

## Documents

| | |
| --- | --- |
| [ER diagram](docs/diagrams/er.png) | [source](docs/diagrams/er.mmd) |
| [Architecture diagram](docs/diagrams/architecture.png) | [source](docs/diagrams/architecture.mmd) |
| [API description](backend/internal/docs/ui/openapi.yaml) | OpenAPI 3, also at `/swagger/` |
| [Database migrations](backend/internal/database/migrations) | versioned SQL, up and down |
| [Database dump](docs/database/projectsphere_demo.sql) | schema and demo data; load it into an empty database with `psql "$DATABASE_URL" -f docs/database/projectsphere_demo.sql` instead of running `seed` (uploaded demo files are not part of it) |
| [Screenshots](docs/screenshots) | every module, desktop, tablet and phone |
| [Test results](docs/TEST_RESULTS.md) | |
| [CI pipeline](.github/workflows/ci.yml) | GitHub Actions |