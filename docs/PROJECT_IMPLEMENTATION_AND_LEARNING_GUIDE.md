# ProjectSphere – Project Implementation & Learning Guide

> **Purpose**: Personal technical handbook for understanding, maintaining, and explaining the complete ProjectSphere implementation during the Beinex/AUREX technical evaluation.

## Implementation Status Tracker

| Module / Deliverable | Status | Verification |
| :--- | :--- | :--- |
| Antigravity Rules (11), Skills (11) & Governance Docs (4) | Implemented | Verified in `.agents/rules/`, `.agents/skills/`, root `.md` |
| Ent ORM Schemas (9 entities) & Generated Client | Implemented & Tested | `go generate ./ent` & `go build ./...` passed |
| Go/Gin Auth, JWT, RBAC & Tenant Isolation Middleware | Implemented & Tested | `TestHashAndVerifyPassword`, `TestGenerateAndParseToken`, `TestMultiTenantIsolationRBACAndE2EWorkflow` passed |
| Super Admin & Organization/User APIs | Implemented & Tested | Covered in `backend/tests/integration_security_test.go` |
| Projects, Members, Tasks, Comments, Attachments, Notifications, Audit Logs | Implemented & Tested | Covered in `backend/tests/integration_security_test.go` (`TestMultiTenantIsolationRBACAndE2EWorkflow` & `TestTaskAttachmentUploadAndDownloadSecurity`) |
| Angular 19 Standalone Frontend (Admin + Tenant Modules) | Implemented & Built | `ng build` succeeded (0 errors), `ng test` 4/4 specs passed |
| Docker Compose + PostgreSQL 16 + Dockerfiles | Implemented & Verified Live | `projectsphere-postgres` (healthy), `projectsphere-backend` (`8081->8080`, `/health` 200), and `projectsphere-frontend` (`4200->80`, 200) running cleanly |
| GitHub Actions CI/CD & Swagger/OpenAPI | Implemented & Passed | `.github/workflows/ci.yml` passed on `main` (run `50527822170`); `backend/docs/swagger.json` generated |

---

## 1. Project Overview & Business Objectives
ProjectSphere is a multi-tenant SaaS Team & Resource Management Platform. It replaces fragmented spreadsheets and chat threads by giving each organization an isolated workspace for projects, team memberships, tasks, comments, file deliverables, notifications, and audit logs, while a Platform Super Admin manages tenant onboarding and status.

## 2. Complete Technology Stack
- **Frontend**: Angular 19, TypeScript (strict), SCSS, Standalone Components, Reactive Forms, Signals & RxJS
- **Backend**: Go 1.26+, Gin (`github.com/gin-gonic/gin`), Ent ORM (`entgo.io/ent`), Swaggo (`github.com/swaggo/swag`)
- **Database**: PostgreSQL 16 (Docker Compose)
- **Security**: `golang.org/x/crypto/bcrypt` (cost 12), HS256 JWT (`github.com/golang-jwt/jwt/v5`), RBAC, server-side tenant isolation
- **CI/CD & Containers**: Docker, Docker Compose, GitHub Actions

## 3. Folder Structure & Responsibilities
- `backend/cmd/api/main.go`: Entrypoint; loads env config, connects to PostgreSQL, runs Ent auto-migration, seeds `SUPER_ADMIN`, starts Gin HTTP server with graceful shutdown.
- `backend/ent/schema/*.go`: 9 Ent schemas (`tenant`, `user`, `project`, `project_member`, `task`, `task_comment`, `task_attachment`, `notification`, `audit_log`).
- `backend/internal/config/config.go`: Environment-based config loader (`DB_DSN`, `JWT_SECRET`, `UPLOAD_DIR`, etc.).
- `backend/internal/domain/errors.go`: Typed domain errors (`AppError` wrapping `ErrNotFound`, `ErrForbidden`, `ErrUnauthorized`, `ErrConflict`, `ErrValidation`, `ErrInactive`).
- `backend/internal/middleware/auth.go`: `AuthMiddleware`, `RequireRoles`, `CORSMiddleware`, and context extractors (`MustUserID`, `MustTenantID`, `MustRole`).
- `backend/internal/service/*.go`: Business logic & transactions (`AuthService`, `AdminService`, `OrgService`, `ProjectService`, `TaskService`, `ActivityService`).
- `backend/internal/handler/*.go`: Gin HTTP handlers binding DTOs and mapping errors via `util.HandleError`.
- `backend/internal/router/router.go`: Route definitions, RBAC middleware chains, `/health`, `/swagger/*any`.
- `frontend/src/app/core/`: `ApiService`, `AuthService`, `ToastService`, `authInterceptor`, `authGuard`/`roleGuard`/`guestGuard`, `ShellComponent`, `api.models.ts`.
- `frontend/src/app/shared/`: `StatusBadgeComponent`, `ToastContainerComponent`, `PaginationComponent`.
- `frontend/src/app/features/`: Lazy-loaded feature components (`auth`, `admin`, `dashboard`, `organization`, `projects`, `tasks`, `activity`).

## 4. Authentication & JWT Workflow
1. User submits email + password on `/login` (`LoginComponent` -> `AuthService.login`).
2. `AuthService.Login` (`backend/internal/service/auth_service.go`) looks up the user by globally unique email in PostgreSQL (`WithTenant()`), verifies the bcrypt hash, checks `user.is_active`, and (for tenant users) checks `tenant.status == ACTIVE`.
3. `util.GenerateToken` signs an HS256 JWT containing `user_id`, `tenant_id` (nil for `SUPER_ADMIN`), and `role`.
4. Angular stores the token and routes to `/admin/dashboard` (`SUPER_ADMIN`) or `/dashboard` (tenant roles).
5. On every API request, `authInterceptor` attaches `Authorization: Bearer <token>`, and `AuthMiddleware` validates the JWT AND checks live user/tenant active status in the database.

## 5. Authorization (RBAC) & Multi-Tenant Isolation
- **RBAC**: `RequireRoles(...)` in `backend/internal/middleware/auth.go` enforces endpoint access:
  - `SUPER_ADMIN` is restricted to `/api/v1/admin/*` and **explicitly excluded** from `/api/v1/projects`, `/api/v1/tasks`, etc. (returns `403 Forbidden`).
  - `ORG_ADMIN` manages organization profile, users, and has full project/task/audit access.
  - `PROJECT_MANAGER` manages projects, members, tasks, assignments, and views audit logs.
  - `TEAM_MEMBER` views assigned projects/tasks, updates status on their own assigned tasks, posts comments, and uploads/downloads deliverables.
- **Tenant Isolation**: `tenant_id` is **never** accepted from request headers, query params, or JSON bodies. `MustTenantID(c)` reads it from the authenticated Gin context, and every repository/service query adds `Where(<entity>.TenantIDEQ(tenantID))`. Cross-tenant IDs return `404 Not Found`.

## 6. Database Transactions (`database.WithTx`)
Multi-step mutations run inside `database.WithTx` (`backend/internal/database/database.go`) with panic recovery and automatic `tx.Rollback()` on error:
1. `AdminService.CreateTenantWithAdmin`: Creates `Tenant` + initial `ORG_ADMIN` `User` + `AuditLog`.
2. `ProjectService.CreateProject`: Creates `Project` + `ProjectMember` rows + `AuditLog`.
3. `TaskService.CreateTask` / `UpdateTask`: Creates/updates `Task` + `Notification` for assignee + `AuditLog`.
4. `TaskService.UploadAttachment`: Writes UUID-named file to `UPLOAD_DIR/<tenant_id>/`, saves `TaskAttachment` + `AuditLog` in DB, and removes the file if the DB transaction fails.

## 7. Testing & Debugging Log
- **Ent + Go 1.27 Compatibility Fix**: `go generate ./ent` initially failed in `golang.org/x/tools@v0.24.0` (`invalid array length -delta * delta`). Root cause: older `x/tools` tokeninternal incompatibility with Go 1.26+. Fixed by upgrading `golang.org/x/tools@latest` (`v0.54.0`).
- **Backend Tests (`go test -v ./...`)**:
  - `internal/util`: `TestHashAndVerifyPassword`, `TestGenerateAndParseToken` — **PASS**.
  - `tests`: `TestHealthEndpoint`, `TestMultiTenantIsolationRBACAndE2EWorkflow` (verifies 401 unauthenticated, Super Admin blocked from tenant routes, transaction rollback on duplicate admin email, cross-tenant 404 isolation, RBAC 403 for `TEAM_MEMBER`, task status update, comment, notification, and suspended-tenant token rejection) — **PASS**.
- **Frontend Tests (`npm test -- --watch=false --browsers=ChromeHeadless`)**:
  - `AppComponent`, `AuthService` (login/token/logout), `LoginComponent` (reactive form validation) — **4 of 4 SUCCESS**.

## 8. Potential Evaluator Questions & Answers
1. **Why is `users.email` globally unique?**
   Because there is a single login screen with no tenant selector. Global uniqueness lets the backend look up the user unambiguously and derive `tenant_id` and `role` from PostgreSQL.
2. **How do you prevent a user from switching tenants by editing a request?**
   The backend ignores any client-supplied `tenant_id` and reads `tenant_id` exclusively from the verified JWT/DB user in `AuthMiddleware`. Every Ent query filters by that server-side `tenant_id`.
3. **What happens if a tenant is suspended while users are still logged in?**
   `AuthMiddleware` queries the user and their tenant on each request and rejects `tenant.Status != ACTIVE` with `403 Forbidden` immediately.
4. **How are uploaded files secured?**
   Files are validated for size and MIME type (magic-byte sniffing via `http.DetectContentType`), stored under a UUID filename outside public static routes, and downloaded only through `/api/v1/attachments/:id/download` after verifying tenant and task access.
5. **Where do you use database transactions and why?**
   In `CreateTenantWithAdmin`, `CreateProject`, `CreateTask`, `UpdateTask`, `AddComment`, and `UploadAttachment` via `database.WithTx`, so partial failures roll back cleanly without leaving orphaned records.


---

## 9. WebSocket Real-Time Communication (`feature/websocket-realtime-updates`)
- **Architecture & Event Flow**:
  - **Endpoint**: `GET /api/v1/ws?token=<jwt>` ([ws_handler.go](file:///c:/BENIEX/Final%20Assessment/backend/internal/handler/ws_handler.go)) upgraded via `github.com/gorilla/websocket` and proxied through Nginx ([nginx.conf](file:///c:/BENIEX/Final%20Assessment/frontend/nginx.conf)) with `Upgrade` / `Connection "upgrade"` headers.
  - **PostgreSQL as Source of Truth**: Mutations persist to PostgreSQL inside `database.WithTx` first; `TaskService` ([task_service.go](file:///c:/BENIEX/Final%20Assessment/backend/internal/service/task_service.go)) broadcasts `TASK_CREATED`, `TASK_UPDATED`, `TASK_STATUS_UPDATED`, `TASK_DELETED`, and `NOTIFICATION_CREATED` **only after** the transaction commits.
- **Authentication, RBAC & Tenant Isolation**:
  - `WSHandler.ServeWS` validates the JWT, checks `user.is_active == true` and `tenant.status == ACTIVE` in PostgreSQL, and blocks `SUPER_ADMIN` (`403 Forbidden`).
  - `ws.Hub` ([hub.go](file:///c:/BENIEX/Final%20Assessment/backend/internal/ws/hub.go)) partitions connections by `tenant_id`. `BroadcastTaskEvent` sends task events to `ORG_ADMIN` and `PROJECT_MANAGER` in the same tenant, and to `TEAM_MEMBER` only if they are the assignee or a member of that project. `SendToUser` delivers `NOTIFICATION_CREATED` strictly to the target `user_id` within `tenant_id`.
- **Angular Integration**:
  - `WebSocketService` ([websocket.service.ts](file:///c:/BENIEX/Final%20Assessment/frontend/src/app/core/services/websocket.service.ts)) manages connection lifecycle, exponential-backoff auto-reconnect, `status` Signal (`connected` / `connecting` / `disconnected`), and `taskEvents$` stream.
  - `ShellComponent` displays the live status pill (`Live` / `Connecting...` / `Offline`) and `TasksComponent` updates task lists and Kanban columns in real time.
- **Testing & Git Merge**:
  - `TestWebSocketAuthIsolationAndRealtimeDelivery` ([websocket_test.go](file:///c:/BENIEX/Final%20Assessment/backend/tests/websocket_test.go)) verified 401 unauthenticated rejection, 403 `SUPER_ADMIN` rejection, multi-client task & notification delivery, unrelated `TEAM_MEMBER` isolation, cross-tenant isolation, and disconnect/reconnect cleanup.
  - `WebSocketService` specs ([websocket.service.spec.ts](file:///c:/BENIEX/Final%20Assessment/frontend/src/app/core/services/websocket.service.spec.ts)) passed (`9 of 9 SUCCESS` total).
  - Developed on branch `feature/websocket-realtime-updates` and merged cleanly into `main`.
