# Test results

Recorded on 18 December 2026 with Go 1.24.7, Node.js 22, PostgreSQL 16 and Chrome. Docker, the CI pipeline and the tests on Windows were checked on 22 December 2026. The README explains how to repeat each run.

| Suite | Passed | Failed |
| --- | --- | --- |
| Backend: unit, integration, security | 51 | 0 |
| Angular | 112 | 0 |
| End to end, on the production build | 3 | 0 |

| Coverage | Statements | Branches | Functions | Lines |
| --- | --- | --- | --- | --- |
| Backend, `internal/` | 85.8% | | | |
| Angular, every file in `src/app` | 96.0% | 92.4% | 94.0% | 97.8% |

Generated Ent code is not counted. Go measures statements only, so the other backend columns are empty. `npm run test:coverage` fails if Angular coverage drops below the limits in `angular.json`.

As a check of the security tests, the tenant filter in `ent/schema/mixin.go` was switched off for one run. Seven tests failed, as they should.

## Docker and CI

| Check | Where | Result |
| --- | --- | --- |
| Docker Compose | Windows with Docker Desktop | Database, backend and frontend started healthy; sign-in worked; a file was uploaded and downloaded |
| GitHub Actions | [Actions tab](https://github.com/TansyaBabu/ProjectSphere/actions) | backend, frontend and e2e jobs passed |
| Angular tests with coverage | Windows laptop | 86 of 86 passed; statements 90.07%, branches 90.56%, functions 73.61%, lines 93.62%. This was before the 26 tests in `features/edges.spec.ts` were added |

## Load test

The load test only reads data, and uses the small demo data set.

### On the developer's Windows laptop

The backend printed its log to the terminal, and Windows, the database and the load generator ran on the same laptop.

| People at once | Requests | Failed | Median | 95 % | 99 % | Result |
| --- | --- | --- | --- | --- | --- | --- |
| 100 | 2,947 | 0 | 4.9 ms | 18.1 ms | 111.4 ms | PASSED |
| 500 | 9,765 | 1 (connection refused) | 28.1 ms | 1.50 s | 2.52 s | FAILED, 95 % above the 500 ms limit |

On this laptop the API serves 100 people at once within the limit. At 500 it answers almost every request, but too slowly.

### On a Linux test machine

API, database and load generator shared one machine with two CPU cores. Each simulated person sends about one read request per second against the small demo data set, so the numbers show how the API handles many people, not how it handles large amounts of data.

100 people:

```text
100 people for 30s, about one request each per 1s

Request             Count     Median       95 %       99 %    Slowest
Comments              282      3.1ms      5.9ms      7.2ms      7.5ms
Dashboard             476        5ms        9ms     12.2ms     21.3ms
Open a task           298      2.6ms      4.7ms      6.8ms      8.2ms
Organization          159      1.7ms      3.3ms      6.4ms      6.9ms
Project list          570      2.8ms      4.9ms      7.5ms     15.6ms
Task list             580      2.7ms      4.8ms      6.7ms      9.1ms
Task search           262      2.5ms      4.5ms      6.9ms      7.6ms
Unread number         292      1.8ms      3.4ms      4.8ms      8.4ms
ALL                  2919      2.8ms      6.3ms      8.9ms     21.3ms

97 requests per second, 0 of 2919 failed

PASSED
```

500 people:

```text
500 people for 30s, about one request each per 1s

Request             Count     Median       95 %       99 %    Slowest
Comments             1479      5.8ms    202.1ms    285.8ms    341.3ms
Dashboard            2177     11.3ms    337.2ms    443.1ms    553.9ms
Open a task          1388      4.8ms    156.2ms    234.7ms    348.5ms
Organization          718        3ms     92.9ms    136.8ms    209.6ms
Project list         2850      5.3ms      162ms    233.3ms    366.7ms
Task list            2858      5.2ms    148.7ms    220.9ms      384ms
Task search          1381      4.8ms    128.6ms    195.9ms    286.9ms
Unread number        1393      2.7ms       91ms    137.2ms    207.3ms
ALL                 14244      5.8ms    179.1ms    316.5ms    553.9ms

475 requests per second, 0 of 14244 failed

PASSED
```

## Backend

- TestPasswordHashing
- TestPasswordProblem
- TestTokenRoundTrip
- TestTokenRejected
- TestDefaultPermissions
- TestRequiredSettings
- TestExampleSecretRefusedInProduction
- TestEnvironmentWinsOverFile
- TestLimiter
- TestCORS
- TestDisconnectedClientIsNotAServerError
- TestPanicBecomesServerError
- TestSecurityHeaders
- TestMayIn
- TestSlugify
- TestCleanFileName
- TestDetectType
- TestSaveOpenDelete
- TestLimitLeavesNothingBehind
- TestKeyCannotLeaveRoot
- TestHealth
- TestLoginRedirectsByRole
- TestLoginFailures
- TestSessionsEnd
- TestTenantDeactivation
- TestTenantRegistration
- TestProjectWorkflow
- TestFiles
- TestPermissionChangesApplyAtOnce
- TestUserRules
- TestValidation
- TestSearchFilterSortAndPages
- TestEveryRouteIsDocumented
- TestMigrationsMatchEntSchema
- TestMigrationsCanBeReverted
- TestErrorsCarryRequestID
- TestEveryRouteNeedsAuthentication
- TestPlatformAndTenantAreasAreSeparate
- TestRoleMatrix
- TestRecordsOfAnotherTenantAnswer404
- TestListsNeverMixTenants
- TestReferencesToAnotherTenantAreRefused
- TestClientCannotChooseTenant
- TestRoleCannotBeRaised
- TestSupportAccessMustBeAuthorized
- TestDatabaseLayerFailsClosed
- TestDemoDataLoadsOnce
- TestPlatformPages
- TestOwnProfileAndOrganization
- TestMembersCommentsAndHistoryFilters
- TestValidationMessages

## Angular

- features/workspace.spec.ts > Shell > shows each role its own menu
- features/workspace.spec.ts > Shell > shows the unread number and signs out
- features/workspace.spec.ts > Dashboard > shows projects, overdue work and history to a manager
- features/workspace.spec.ts > Dashboard > speaks of own work to a member and leaves out the history
- features/workspace.spec.ts > OrganizationPage > changes one permission of one role
- features/workspace.spec.ts > OrganizationPage > authorizes support with a reason, and ends it
- features/workspace.spec.ts > OrganizationPage > saves the profile and refreshes the name in the header
- features/workspace.spec.ts > Activity > reads platform events for a super admin, and hides addresses from managers
- features/workspace.spec.ts > Notifications > marks a notification as read and opens its task
- features/workspace.spec.ts > Notifications > marks everything as read
- features/workspace.spec.ts > Profile > saves details and changes the password
- features/workspace.spec.ts > session restore > drops a token that no longer works
- features/workspace.spec.ts > messages and questions > answers a question with yes or no
- features/workspace.spec.ts > messages and questions > shows the same message once and can dismiss it
- features/tasks/tasks.spec.ts > TaskDetail > shows the task, its comments and files, without buttons the user may not use
- features/tasks/tasks.spec.ts > TaskDetail > adds a comment, and never an empty one
- features/tasks/tasks.spec.ts > TaskDetail > deletes a comment or file only after a yes
- features/tasks/tasks.spec.ts > TaskDetail > uploads a file and shows why the server refuses one
- features/tasks/tasks.spec.ts > TaskDetail > hands a downloaded file to the browser under its own name
- features/tasks/tasks.spec.ts > TaskDetail > lets a manager delete the task and returns to the project
- features/tasks/tasks.spec.ts > TaskDetail > says that a task of another organization is not found
- features/tasks/tasks.spec.ts > TaskForm > offers the manager and active members only
- features/tasks/tasks.spec.ts > TaskForm > creates a task and sends empty fields as null
- features/tasks/tasks.spec.ts > TaskForm > keeps the values of a task being edited
- features/tasks/tasks.spec.ts > Tasks > asks only for own tasks on "My tasks", and refreshes after a move
- features/tasks/tasks.spec.ts > Tasks > asks for every visible task on "All tasks" and applies filters
- features/admin/admin.spec.ts > platform area > shows the number of tenants and the list with contacts
- features/admin/admin.spec.ts > platform area > offers to load the dashboard again after an error
- features/admin/admin.spec.ts > platform area > registers an organization with its first admin
- features/admin/admin.spec.ts > platform area > asks before deactivating a tenant
- features/admin/admin.spec.ts > platform area > saves the contact details of a tenant
- features/admin/admin.spec.ts > platform area > has no support view without authorization, and a read-only one with it
- features/admin/admin.spec.ts > platform area > checks the limits of the platform settings
- features/projects/projects.spec.ts > ProjectDetail > gives the manager of the project all actions
- features/projects/projects.spec.ts > ProjectDetail > gives a manager of another project no actions
- features/projects/projects.spec.ts > ProjectDetail > adds a member, and explains why one cannot be removed
- features/projects/projects.spec.ts > ProjectDetail > deletes the project only after a yes
- features/projects/projects.spec.ts > Projects > offers "Create project" only with the permission
- features/projects/projects.spec.ts > Projects > opens the new project after creating it
- features/people/people.spec.ts > People > is read-only for project managers
- features/people/people.spec.ts > People > does not let admins lock themselves out
- features/people/people.spec.ts > People > adds a person, and shows a taken email on its field
- features/people/people.spec.ts > People > edits a person without touching the password
- features/people/people.spec.ts > People > asks before deactivating and passes on a refusal
- features/people/people.spec.ts > People > sets a new password
- shared/shared.spec.ts > DataTable with ListStore > goes from loading to rows, and pages through them
- shared/shared.spec.ts > DataTable with ListStore > sorts on the server and reports the direction
- shared/shared.spec.ts > DataTable with ListStore > tells an empty list from a filter without matches
- shared/shared.spec.ts > DataTable with ListStore > ignores the late answer of an older request
- shared/shared.spec.ts > DataTable with ListStore > shows an error and loads again on request
- shared/shared.spec.ts > small components > names statuses in words
- shared/shared.spec.ts > small components > works out how much of the planned time has passed
- shared/shared.spec.ts > small components > marks a project as late only when work trails time
- shared/shared.spec.ts > small components > offers the status menu only to those who may move the task
- features/auth/login.spec.ts > Login > shows the platform name and offers no way to choose an organization
- features/auth/login.spec.ts > Login > explains what is missing and sends nothing
- features/auth/login.spec.ts > Login > refuses a malformed email
- features/auth/login.spec.ts > Login > takes a super_admin to /admin/dashboard
- features/auth/login.spec.ts > Login > takes a team_member to /app/dashboard
- features/auth/login.spec.ts > Login > does not follow a return address outside the area of the user
- features/auth/login.spec.ts > Login > shows the reason when the server refuses
- features/projects/project-form.spec.ts > ProjectForm > offers only people who can manage, and the creator by default
- features/projects/project-form.spec.ts > ProjectForm > stops an end date before the start date
- features/projects/project-form.spec.ts > ProjectForm > creates a project and sends empty dates as null
- features/projects/project-form.spec.ts > ProjectForm > puts a server message on its field when editing
- core/auth/auth.spec.ts > session, interceptors and guards > adds the token to API calls and to nothing else
- core/auth/auth.spec.ts > session, interceptors and guards > ends the session and goes to login when the server answers 401
- core/auth/auth.spec.ts > session, interceptors and guards > signs out locally even if the server cannot be reached
- core/auth/auth.spec.ts > session, interceptors and guards > keeps the areas of the roles apart
- core/auth/auth.spec.ts > session, interceptors and guards > opens permission pages only with the permission
- core/ui/validators.spec.ts > validators > treats spaces as empty
- core/ui/validators.spec.ts > validators > password Demo@1234
- core/ui/validators.spec.ts > validators > password short1A
- core/ui/validators.spec.ts > validators > password alllower123
- core/ui/validators.spec.ts > validators > password ALLUPPER123
- core/ui/validators.spec.ts > validators > password NoDigitsHere
- core/ui/validators.spec.ts > validators > phone +91 20 5550 1200
- core/ui/validators.spec.ts > validators > phone
- core/ui/validators.spec.ts > validators > phone call me
- core/ui/validators.spec.ts > validators > project code METRO
- core/ui/validators.spec.ts > validators > project code A1
- core/ui/validators.spec.ts > validators > project code 1A
- core/ui/validators.spec.ts > validators > project code A
- core/ui/validators.spec.ts > validators > project code A-B
- core/ui/validators.spec.ts > validators > wants the end date on or after the start date
- core/ui/validators.spec.ts > validators > prefers the words of the server

- features/edges.spec.ts > routes > loads a real page behind every lazy route
- features/edges.spec.ts > routes > protects both areas with a guard and gives every page a title
- features/edges.spec.ts > routes > names the browser tab after the page
- features/edges.spec.ts > search and filters reach the server > on projects
- features/edges.spec.ts > search and filters reach the server > on people
- features/edges.spec.ts > search and filters reach the server > on organizations
- features/edges.spec.ts > search and filters reach the server > on activity history
- features/edges.spec.ts > search and filters reach the server > on tasks, including overdue only
- features/edges.spec.ts > search and filters reach the server > on notifications, with pages
- features/edges.spec.ts > failures are explained, and pages can load again > notifications: an alert without a target refreshes the list, and errors can be retried
- features/edges.spec.ts > failures are explained, and pages can load again > platform settings: retry after a failed load, show a refused save
- features/edges.spec.ts > failures are explained, and pages can load again > organization detail: refused save, refused status change, support view, retry
- features/edges.spec.ts > failures are explained, and pages can load again > organization page: refused saves are shown, and a failed load can be retried
- features/edges.spec.ts > failures are explained, and pages can load again > organization page: a refused support grant shows its reason
- features/edges.spec.ts > project page > can be loaded again after an error
- features/edges.spec.ts > project page > edits the project, or closes the form without saving
- features/edges.spec.ts > project page > creates a task and reloads the list and the progress
- features/edges.spec.ts > project page > explains why a person cannot be added
- features/edges.spec.ts > task page > can be loaded again after an error
- features/edges.spec.ts > task page > loads more comments on request
- features/edges.spec.ts > task page > edits the task, or closes the form without saving
- features/edges.spec.ts > task page > shows the new status after a move
- features/edges.spec.ts > task page > explains every refused action
- features/edges.spec.ts > dialogs > closes with its button and with Escape
- features/edges.spec.ts > dialogs > people: closes the person and password forms without saving
- features/edges.spec.ts > dialogs > projects and organizations: the new-item form closes and clears the address

## End to end

- from a new organization to a finished task (6.2s)
- one organization cannot open the records of another (2.9s)
- signing out ends the session (1.3s)