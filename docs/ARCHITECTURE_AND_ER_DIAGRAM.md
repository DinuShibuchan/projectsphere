# ProjectSphere Architecture & Database ER Diagram

## Approved Architectural Decisions
1. **Tenant Registration**: Super Admin-only tenant creation (`POST /api/v1/admin/tenants`) creates the organization and its initial `ORG_ADMIN` account inside an atomic database transaction. No public organization self-registration is exposed.
2. **Global Email Uniqueness**: `users.email` is globally unique at the PostgreSQL level (`UNIQUE` constraint). Login resolves `user_id`, `tenant_id`, and `role` from PostgreSQL.
3. **Attachment Storage**: Local filesystem storage in a mounted Docker volume (`UPLOAD_DIR`), using UUID-based filenames, size/MIME validation, and authenticated, tenant-authorized download endpoints (no public static URLs).
4. **CI/CD**: GitHub Actions (`.github/workflows/ci.yml`).
5. **Database**: PostgreSQL 16 via Docker Compose with named persistent volume, environment-based credentials, and health checks.

## System Architecture

```mermaid
flowchart LR
    Browser["Angular 19 SPA<br/>(Standalone + Signals + SCSS)"] -->|REST JSON + Bearer JWT| Gin["Go Gin API Server<br/>(Auth, RBAC, Tenant Middleware)"]
    Gin --> Service["Service Layer<br/>(Business Logic + Tx)"]
    Service --> Ent["Ent ORM Repository<br/>(Tenant-Scoped Queries)"]
    Ent --> PG[("PostgreSQL 16<br/>(Docker Volume)")]
    Service --> Disk[("Local Volume<br/>UUID Attachments")]
```

## Database ER Diagram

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
```
