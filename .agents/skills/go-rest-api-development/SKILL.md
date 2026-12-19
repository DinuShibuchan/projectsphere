---
name: go-rest-api-development
description: >-
  Implement layered Go + Gin REST API endpoints (DTOs, repository, service,
  handler, Swagger annotations, and route registration) for ProjectSphere. Use
  when building or modifying backend endpoints.
---

# Go REST API Development Skill

## Steps
1. Define request/response DTOs in `backend/internal/dto/` with `binding` validation tags.
2. Implement tenant-scoped Ent queries in `backend/internal/repository/`.
3. Implement business rules, RBAC checks, and transaction orchestration in `backend/internal/service/`.
4. Implement Gin handler in `backend/internal/handler/` with:
   - `c.ShouldBindJSON` / `c.ShouldBindQuery` validation.
   - Extraction of `user_id`, `tenant_id`, and `role` from Gin context.
   - Centralized error mapping via `response.Error(c, err)`.
   - Swaggo annotations (`@Summary`, `@Tags`, `@Security BearerAuth`, `@Router`).
5. Register routes in `backend/internal/router/` with `AuthMiddleware` and `RequireRoles(...)`.
6. Verify with `go vet ./...` and `go test ./...`.
