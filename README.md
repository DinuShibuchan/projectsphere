# ProjectSphere – Multi-Tenant Team & Resource Management Platform

ProjectSphere is a centralized, multi-tenant SaaS application built with **Angular 19**, **Go (Gin)**, **Ent ORM**, and **PostgreSQL 16** for the AUREX / Beinex Final Full-Stack Internship Assessment.

---

## Key Features & Architecture

- **Single Login Panel, Server-Resolved Routing**: Both Platform Super Admins and Tenant Users authenticate via `POST /api/v1/auth/login`. Globally unique emails allow PostgreSQL to resolve `user_id`, `tenant_id`, and `role` server-side.
- **Super Admin Governance**: `SUPER_ADMIN` creates organizations (`POST /api/v1/admin/tenants`) with an initial `ORG_ADMIN` atomically, activates/suspends tenants, and views platform settings/activity without unrestricted access to tenant business records.
- **Strict Multi-Tenant Isolation**: Every tenant-owned entity (`users`, `projects`, `tasks`, `task_comments`, `task_attachments`, `notifications`, `audit_logs`) is scoped by `tenant_id` extracted from the verified JWT context.
- **Role-Based Access Control (RBAC)**:
  - `SUPER_ADMIN`: Platform tenant lifecycle & settings.
  - `ORG_ADMIN`: Organization profile, user management, projects, tasks, audit logs.
  - `PROJECT_MANAGER`: Projects, project membership, tasks, assignments, audit logs.
  - `TEAM_MEMBER`: Assigned projects/tasks, status updates, comments, file deliverables, notifications.
- **Secure File Attachments**: Stored locally in `UPLOAD_DIR` under UUID filenames (never exposed via public static URLs), validated for size and MIME type, and served through authenticated, tenant-scoped download endpoints.

See [docs/ARCHITECTURE_AND_ER_DIAGRAM.md](./docs/ARCHITECTURE_AND_ER_DIAGRAM.md) and [docs/PROJECT_IMPLEMENTATION_AND_LEARNING_GUIDE.md](./docs/PROJECT_IMPLEMENTATION_AND_LEARNING_GUIDE.md) for full technical details.

---

## Prerequisites

- **Go** `1.24+` (developed on `1.27.3`)
- **Node.js** `22+` & **npm** `10+`
- **Docker** & **Docker Compose** (for PostgreSQL 16 & containerized deployment)

---

## Environment Configuration

Copy `.env.example` to `.env` at the repository root and update secrets before running:

```bash
cp .env.example .env
```

Key variables:
- `DB_DSN`: PostgreSQL connection string
- `JWT_SECRET`: Secret key for HS256 JWT signing
- `UPLOAD_DIR`: Directory for task attachments (default `./uploads`)
- `SEED_SUPER_ADMIN_EMAIL` / `SEED_SUPER_ADMIN_PASSWORD`: Initial Super Admin credentials seeded on first startup

---

## Running with Docker Compose

```bash
docker compose up --build -d
```

- **Frontend**: `http://localhost:4200`
- **Backend API**: `http://localhost:8080`
- **Health Check**: `http://localhost:8080/health`
- **Swagger UI**: `http://localhost:8080/swagger/index.html`

---

## Local Development Setup

### 1. Start PostgreSQL
```bash
docker compose up -d postgres
```

### 2. Run Go Backend
```bash
cd backend
go mod tidy
go run ./cmd/api
```

### 3. Run Angular Frontend
```bash
cd frontend
npm install
npm start
```

---

## Automated Testing

### Backend (Unit, Integration, Transaction Rollback & Multi-Tenant Security)
```bash
cd backend
go vet ./...
go test -v ./...
```

### Frontend (Angular Build & Unit Tests)
```bash
cd frontend
npm run build
npm test -- --watch=false --browsers=ChromeHeadless
```
