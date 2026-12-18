# Test results

Recorded on 18 December 2026 with Go 1.24.7, Node.js 22, PostgreSQL 16 and Chrome. The README explains how to repeat each run.

| Suite | Passed | Failed |
| --- | --- | --- |
| Backend: unit, integration, security | 43 | 0 |
| Angular | 41 | 0 |
| End to end, on the production build | 3 | 0 |

Backend statement coverage of `internal/`: 77.9%. Generated Ent code is not counted.

As a check of the security tests, the tenant filter in `ent/schema/mixin.go` was switched off for one run. Seven tests failed, as they should.

The Docker images and the CI pipeline were not run for this record.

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

## Angular

- frontend  src/app/shared/shared.spec.ts > DataTable with ListStore > goes from loading to rows, and pages through them
- frontend  src/app/shared/shared.spec.ts > DataTable with ListStore > sorts on the server and reports the direction
- frontend  src/app/shared/shared.spec.ts > DataTable with ListStore > tells an empty list from a filter without matches
- frontend  src/app/shared/shared.spec.ts > DataTable with ListStore > ignores the late answer of an older request
- frontend  src/app/shared/shared.spec.ts > DataTable with ListStore > shows an error and loads again on request
- frontend  src/app/shared/shared.spec.ts > small components > names statuses in words
- frontend  src/app/shared/shared.spec.ts > small components > works out how much of the planned time has passed
- frontend  src/app/shared/shared.spec.ts > small components > marks a project as late only when work trails time
- frontend  src/app/shared/shared.spec.ts > small components > offers the status menu only to those who may move the task
- frontend  src/app/features/auth/login.spec.ts > Login > shows the platform name and offers no way to choose an organization
- frontend  src/app/features/auth/login.spec.ts > Login > explains what is missing and sends nothing
- frontend  src/app/features/auth/login.spec.ts > Login > refuses a malformed email
- frontend  src/app/features/auth/login.spec.ts > Login > takes a super_admin to /admin/dashboard
- frontend  src/app/features/auth/login.spec.ts > Login > takes a team_member to /app/dashboard
- frontend  src/app/features/auth/login.spec.ts > Login > does not follow a return address outside the area of the user
- frontend  src/app/features/auth/login.spec.ts > Login > shows the reason when the server refuses
- frontend  src/app/features/projects/project-form.spec.ts > ProjectForm > offers only people who can manage, and the creator by default
- frontend  src/app/features/projects/project-form.spec.ts > ProjectForm > stops an end date before the start date
- frontend  src/app/features/projects/project-form.spec.ts > ProjectForm > creates a project and sends empty dates as null
- frontend  src/app/features/projects/project-form.spec.ts > ProjectForm > puts a server message on its field when editing
- frontend  src/app/core/auth/auth.spec.ts > session, interceptors and guards > adds the token to API calls and to nothing else
- frontend  src/app/core/auth/auth.spec.ts > session, interceptors and guards > ends the session and goes to login when the server answers 401
- frontend  src/app/core/auth/auth.spec.ts > session, interceptors and guards > signs out locally even if the server cannot be reached
- frontend  src/app/core/auth/auth.spec.ts > session, interceptors and guards > keeps the areas of the roles apart
- frontend  src/app/core/auth/auth.spec.ts > session, interceptors and guards > opens permission pages only with the permission
- frontend  src/app/core/ui/validators.spec.ts > validators > treats spaces as empty
- frontend  src/app/core/ui/validators.spec.ts > validators > password Demo@1234
- frontend  src/app/core/ui/validators.spec.ts > validators > password short1A
- frontend  src/app/core/ui/validators.spec.ts > validators > password alllower123
- frontend  src/app/core/ui/validators.spec.ts > validators > password ALLUPPER123
- frontend  src/app/core/ui/validators.spec.ts > validators > password NoDigitsHere
- frontend  src/app/core/ui/validators.spec.ts > validators > phone +91 20 5550 1200
- frontend  src/app/core/ui/validators.spec.ts > validators > phone
- frontend  src/app/core/ui/validators.spec.ts > validators > phone call me
- frontend  src/app/core/ui/validators.spec.ts > validators > project code METRO
- frontend  src/app/core/ui/validators.spec.ts > validators > project code A1
- frontend  src/app/core/ui/validators.spec.ts > validators > project code 1A
- frontend  src/app/core/ui/validators.spec.ts > validators > project code A
- frontend  src/app/core/ui/validators.spec.ts > validators > project code A-B
- frontend  src/app/core/ui/validators.spec.ts > validators > wants the end date on or after the start date
- frontend  src/app/core/ui/validators.spec.ts > validators > prefers the words of the server

## End to end

- from a new organization to a finished task (6.2s)
- one organization cannot open the records of another (2.9s)
- signing out ends the session (1.3s)
