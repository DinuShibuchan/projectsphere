# ProjectSphere – Multi-Tenant Team & Resource Management Platform

**ProjectSphere** is a centralized, multi-tenant SaaS Team & Resource Management Platform built for the **AUREX / Beinex Final Full-Stack Internship Assessment**. It enables organizations to manage employees, projects, team memberships, tasks, comments, file deliverables, in-app notifications, and audit logs within strictly isolated tenant workspaces, while a Platform Super Admin governs tenant onboarding and lifecycle.

---

## Table of Contents
1. [Technology Stack](#technology-stack)
2. [System Architecture](#system-architecture)
3. [Database Design & ER Diagram](#database-design--er-diagram)
4. [Core Requirements & Security Architecture](#core-requirements--security-architecture)
5. [Additional Implemented Features (Beyond Core Spec)](#additional-implemented-features-beyond-core-spec)
6. [Prerequisites & Environment Setup](#prerequisites--environment-setup)
7. [Running with Docker Compose](#running-with-docker-compose)
8. [Local Development Setup](#local-development-setup)
9. [API Documentation & Postman Collection](#api-documentation--postman-collection)
10. [Automated Testing & CI/CD](#automated-testing--cicd)
11. [Submission Evidence (`output/`)](#submission-evidence-output)
12. [Project Documentation Index](#project-documentation-index)

---

## Technology Stack

| Layer | Technologies |
| :--- | :--- |
| **Frontend** | Angular 19, TypeScript (strict), SCSS, Standalone Components, Reactive Forms, Signals & RxJS |
| **Backend** | Go (`1.26+`), Gin REST Framework, Ent ORM, Gorilla WebSocket, Swaggo (OpenAPI/Swagger) |
| **Database** | PostgreSQL 16 (Docker Compose with named persistent volume & health checks) |
| **Security** | `bcrypt` (cost 12), HS256 JWT, RBAC middleware, server-side tenant isolation, UUID file storage |
| **DevOps & CI** | Docker, Docker Compose, Nginx reverse proxy, GitHub Actions (`.github/workflows/ci.yml`) |

---

## System Architecture

```mermaid
flowchart LR
    Browser["Angular 19 SPA<br/>(Standalone + Signals + SCSS)"] -->|REST JSON + Bearer JWT| Nginx["Nginx Proxy<br/>(:4200)"]
    Browser <-->|WebSocket /api/v1/ws| Nginx
    Nginx -->|/api/*| Gin["Go Gin API Server<br/>(Auth, RBAC, Tenant & WS Hub)"]
    Gin --> Service["Service Layer<br/>(Business Logic + WithTx)"]
    Service --> Ent["Ent ORM<br/>(Tenant-Scoped Queries)"]
    Ent --> PG[("PostgreSQL 16<br/>(Persistent Volume)")]
    Service --> Disk[("Local Volume<br/>(UUID Attachments)")]
```

### Layered Monorepo Structure
- `backend/cmd/api/` — Application entrypoint, DB connection, Ent auto-migration, initial `SUPER_ADMIN` seed, graceful shutdown.
- `backend/ent/schema/` — 9 Ent ORM schemas (`Tenant`, `User`, `Project`, `ProjectMember`, `Task`, `TaskComment`, `TaskAttachment`, `Notification`, `AuditLog`).
- `backend/internal/` — Strict separation across `config/`, `database/`, `domain/`, `dto/`, `handler/`, `middleware/`, `service/`, `ws/`, `router/`, and `util/`.
- `backend/tests/` — Integration, transaction rollback, RBAC, multi-tenant isolation, attachment security, and WebSocket tests.
- `frontend/src/app/` — Feature-based Angular architecture (`core/`, `shared/`, `features/`).

---

## Database Design & ER Diagram

```mermaid
erDiagram
    TENANTS ||--o{ USERS : has
    TENANTS ||--o{ PROJECTS : owns
    TENANTS ||--o{ TASKS : scopes
    TENANTS ||--o{ NOTIFICATIONS : scopes
    TENANTS ||--o{ AUDIT_LOGS : scopes

    USERS ||--o{ PROJECTS : manages
    USERS ||--o{ PROJECT_MEMBERS : joins
    PROJECTS ||--o{ PROJECT_MEMBERS : contains

    PROJECTS ||--o{ TASKS : contains
    USERS ||--o{ TASKS : assigned_to
    USERS ||--o{ TASKS : created_by

    TASKS ||--o{ TASK_COMMENTS : has
    USERS ||--o{ TASK_COMMENTS : writes

    TASKS ||--o{ TASK_ATTACHMENTS : has
    USERS ||--o{ TASK_ATTACHMENTS : uploads

    USERS ||--o{ NOTIFICATIONS : receives
    USERS ||--o{ AUDIT_LOGS : performs

    TENANTS {
        uuid id PK
        string name
        string slug UK
        string contact_email
        string contact_phone
        string status
        timestamp created_at
        timestamp updated_at
    }
    USERS {
        uuid id PK
        uuid tenant_id FK
        string full_name
        string email UK
        string password_hash
        string role
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }
    PROJECTS {
        uuid id PK
        uuid tenant_id FK
        string name
        text description
        string status
        string priority
        date start_date
        date end_date
        uuid manager_id FK
        timestamp created_at
        timestamp updated_at
    }
    PROJECT_MEMBERS {
        uuid id PK
        uuid project_id FK
        uuid user_id FK
        string role
        timestamp joined_at
    }
    TASKS {
        uuid id PK
        uuid tenant_id FK
        uuid project_id FK
        string title
        text description
        string status
        string priority
        date due_date
        uuid assignee_id FK
        uuid created_by_id FK
        timestamp created_at
        timestamp updated_at
    }
    TASK_COMMENTS {
        uuid id PK
        uuid tenant_id FK
        uuid task_id FK
        uuid author_id FK
        text body
        timestamp created_at
    }
    TASK_ATTACHMENTS {
        uuid id PK
        uuid tenant_id FK
        uuid task_id FK
        uuid uploaded_by_id FK
        string original_name
        string storage_key UK
        string mime_type
        int64 size_bytes
        timestamp created_at
    }
    NOTIFICATIONS {
        uuid id PK
        uuid tenant_id FK
        uuid user_id FK
        string title
        string message
        string type
        boolean is_read
        uuid entity_id
        timestamp created_at
    }
    AUDIT_LOGS {
        uuid id PK
        uuid tenant_id FK
        uuid actor_id FK
        string action
        string entity_type
        uuid entity_id
        jsonb metadata
        timestamp created_at
    }
```

---

## Core Requirements & Security Architecture

- **Single Login Panel & Server-Resolved Routing**: Both `SUPER_ADMIN` and tenant users log in via `POST /api/v1/auth/login`. Globally unique `users.email` allows PostgreSQL to resolve `user_id`, `tenant_id`, and `role` server-side without a frontend tenant selector.
- **Strict Multi-Tenant Isolation**: `tenant_id` is extracted exclusively from the verified JWT/DB context in `AuthMiddleware`—never from client headers, query params, or JSON bodies. Every tenant-owned query filters by `tenant_id` and returns `404` on cross-tenant access attempts.
- **Role-Based Access Control (RBAC)**:
  - `SUPER_ADMIN`: Manages tenant creation/status, platform settings, and platform-level audit activity; blocked (`403`) from tenant business records.
  - `ORG_ADMIN`: Manages organization profile, users/roles, projects, tasks, and audit logs.
  - `PROJECT_MANAGER`: Manages projects, project memberships, tasks, assignments, and audit logs.
  - `TEAM_MEMBER`: Views assigned projects/tasks, updates status on assigned tasks, posts comments, uploads/downloads deliverables, and views notifications.
- **Atomic Database Transactions (`database.WithTx`)**: Multi-step mutations (tenant + initial `ORG_ADMIN`, project + members, task + notification, comment + notification, attachment metadata + audit log) run inside PostgreSQL transactions with automatic rollback on failure.
- **Secure File Attachments**: Stored on a mounted Docker volume (`UPLOAD_DIR`) under UUID filenames outside static routes, validated via size limits and `http.DetectContentType` MIME sniffing, and served exclusively via authenticated, tenant-scoped `GET /api/v1/attachments/:id/download`.

---

## Additional Implemented Features (Beyond Core Spec)

To elevate real-world usability and demonstrate full-stack engineering depth while preserving 100% compatibility with the core assessment requirements:

1. **WebSocket Real-Time Updates (`GET /api/v1/ws`)**:
   - JWT-authenticated, RBAC-enforced, tenant-isolated Gorilla WebSocket hub ([hub.go](file:///c:/BENIEX/Final%20Assessment/backend/internal/ws/hub.go), [ws_handler.go](file:///c:/BENIEX/Final%20Assessment/backend/internal/handler/ws_handler.go)).
   - Broadcasts `TASK_CREATED`, `TASK_UPDATED`, `TASK_STATUS_UPDATED`, `TASK_DELETED`, `TASK_COMMENT_ADDED`, and `NOTIFICATION_CREATED` **only after** PostgreSQL transactions commit.
   - Angular [websocket.service.ts](file:///c:/BENIEX/Final%20Assessment/frontend/src/app/core/services/websocket.service.ts) provides auto-reconnect, live topbar connection status (`Live` / `Connecting...` / `Offline`), and real-time Table/Kanban/Comment/Notification updates.
2. **Live Team Presence (`GET /api/v1/presence`)**:
   - Tracks active connections per tenant and displays green `● Online` indicators next to active members in Organization Users and Project Members.
3. **Interactive Kanban Board with Drag-and-Drop**:
   - Toggle between **Table View** and **Kanban Board** (`TODO`, `IN_PROGRESS`, `IN_REVIEW`, `DONE`) with HTML5 drag-and-drop status updates.
4. **Self-Service Profile & Change Password (`/profile`)**:
   - Authenticated `PATCH /api/v1/auth/password` verifying current password, enforcing strong password policy (8+ chars, 1 uppercase, 1 number, 1 symbol), and logging `USER_PASSWORD_CHANGED`.
5. **Form Validation Popups, Password Eye Toggles, Live Search & CSV Export**:
   - Shared `validateFormWithToast` missing-field popup + inline validation across all forms.
   - Show/hide password eye toggle on every password input.
   - 250ms debounced live search (`SearchInputComponent`), **Remove Filter**, **Sort Order** (`Newest First` / `Oldest First`), CSV export on Tasks & Audit Logs, and visual progress bars on Dashboards.

---

## Prerequisites & Environment Setup

- **Go** `1.24+` (developed on `1.27.3`)
- **Node.js** `22+` & **npm** `10+`
- **Docker** & **Docker Compose**

Copy `.env.example` to `.env` at the repository root:

```powershell
Copy-Item .env.example .env
```

> **Note on Windows Port Conflicts**: If local Oracle (`8080`) or local PostgreSQL (`5432`) services occupy default ports on your host, set `BACKEND_PORT=8081` and `POSTGRES_PORT=5433` in `.env` (internal Docker networking remains `backend:8080` and `postgres:5432`).

---

## Running with Docker Compose

```powershell
docker compose up --build -d
```

- **Frontend UI**: `http://localhost:4200`
- **Backend API**: `http://localhost:8081` (or `8080` depending on `BACKEND_PORT`)
- **Health Check**: `http://localhost:8081/health`
- **Swagger / OpenAPI UI**: `http://localhost:8081/swagger/index.html`

---

## Local Development Setup

### 1. Start PostgreSQL
```powershell
docker compose up -d postgres
```

### 2. Run Go Backend
```powershell
cd backend
go mod tidy
go run ./cmd/api
```

### 3. Run Angular Frontend
```powershell
cd frontend
npm install
npm start
```

---

## API Documentation & Postman Collection

- **Swagger UI**: `http://localhost:8081/swagger/index.html` (generated specs in `backend/docs/`).
- **Postman Collection**: Import [docs/ProjectSphere.postman_collection.json](file:///c:/BENIEX/Final%20Assessment/docs/ProjectSphere.postman_collection.json) for pre-configured Auth, Super Admin, Tenant, Project, Task, Attachment, Presence, and Security (`401`/`403`/`404`) test requests.

---

## Automated Testing & CI/CD

### Backend Tests (Unit, Integration, Transactions, RBAC, Tenant Isolation & WebSocket)
```powershell
cd backend
go vet ./...
go test -v -count=1 ./internal/util ./tests
```

### Frontend Tests (Production Build & Karma/ChromeHeadless Unit Tests)
```powershell
cd frontend
npm run build -- --configuration production
npm test -- --watch=false --browsers=ChromeHeadless
```

### CI/CD Pipeline
- Configured in [.github/workflows/ci.yml](file:///c:/BENIEX/Final%20Assessment/.github/workflows/ci.yml) running Go `vet`/`build`/`test` and Angular production `build` + `ng test` on every push/PR to `main`.

---

## Submission Evidence (`output/`)

All verification screenshots and walkthrough recordings are organized in `output/`:

| Folder | Contents | Count |
| :--- | :--- | :--- |
| [output/01_swagger_api_docs/](file:///c:/BENIEX/Final%20Assessment/output/01_swagger_api_docs) | Swagger UI overview, expanded models, `/health`, and `doc.json` | 4 screenshots |
| [output/02_postman_api_tests/](file:///c:/BENIEX/Final%20Assessment/output/02_postman_api_tests) | End-to-end Postman API responses + `401`/`403`/`404` security checks + file upload | 29 screenshots |
| [output/03_frontend_ui/](file:///c:/BENIEX/Final%20Assessment/output/03_frontend_ui) | Every Angular page, role view, Kanban board, Task Details, and all create/edit modals | 21 screenshots |
| [output/04_terminal_and_ci/](file:///c:/BENIEX/Final%20Assessment/output/04_terminal_and_ci) | Go tests, Angular build/tests, `docker compose ps`, and `git log` + GitHub Actions CI | 4 screenshots |
| [output/05_demo_video/](file:///c:/BENIEX/Final%20Assessment/output/05_demo_video) | [ProjectSphere_UI_Walkthrough.webm](file:///c:/BENIEX/Final%20Assessment/output/05_demo_video/ProjectSphere_UI_Walkthrough.webm) paced UI walkthrough | 1 video |

---

## Project Documentation Index

- [docs/ARCHITECTURE_AND_ER_DIAGRAM.md](file:///c:/BENIEX/Final%20Assessment/docs/ARCHITECTURE_AND_ER_DIAGRAM.md) — Architecture & Database ER diagrams
- [docs/PROJECT_IMPLEMENTATION_AND_LEARNING_GUIDE.md](file:///c:/BENIEX/Final%20Assessment/docs/PROJECT_IMPLEMENTATION_AND_LEARNING_GUIDE.md) — Full technical handbook & evaluator Q&A
- [DEVELOPMENT_GUIDELINES.md](file:///c:/BENIEX/Final%20Assessment/DEVELOPMENT_GUIDELINES.md) — Coding & architecture standards
- [CODE_REVIEW_CHECKLIST.md](file:///c:/BENIEX/Final%20Assessment/CODE_REVIEW_CHECKLIST.md) — Stage-end QA checklist
- [TESTING_GUIDELINES.md](file:///c:/BENIEX/Final%20Assessment/TESTING_GUIDELINES.md) — Test pyramid & verification rules
- [AI_CODE_VALIDATION.md](file:///c:/BENIEX/Final%20Assessment/AI_CODE_VALIDATION.md) — AI-assisted code verification protocol
