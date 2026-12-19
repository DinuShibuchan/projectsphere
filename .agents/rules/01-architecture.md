---
description: ProjectSphere monorepo architecture and code organization standards
---

# 01 - Architecture & Code Organization

- Maintain a clean monorepo layout: `backend/` (Go/Gin/Ent), `frontend/` (Angular), `docs/`, `.github/workflows/`.
- Backend layers must remain strictly separated:
  - `internal/handler/`: HTTP parsing, DTO binding, status codes, calling services. Never access Ent/DB directly.
  - `internal/service/`: Business logic, RBAC/ownership checks, transaction orchestration.
  - `internal/repository/`: Ent ORM queries, tenant-scoped predicates, transaction helpers.
  - `internal/dto/`: Request/response structs with `binding` validation tags.
  - `internal/middleware/`: JWT auth, RBAC, tenant context, structured logging, error recovery.
- Frontend layers must remain strictly separated:
  - `src/app/core/`: AuthService, guards, interceptors, layout shell, API models.
  - `src/app/shared/`: Reusable UI components (tables, modals, status badges, pagination, toasts).
  - `src/app/features/`: Lazy-loaded feature modules (`auth`, `admin`, `dashboard`, `organization`, `projects`, `tasks`, `activity`).
- Keep functions small and single-purpose. Avoid unnecessary abstractions or overengineering.
