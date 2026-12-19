---
name: jwt-rbac-implementation
description: >-
  Implement and verify bcrypt password hashing, JWT issuance/validation, auth
  middleware, and role-based access control (SUPER_ADMIN, ORG_ADMIN,
  PROJECT_MANAGER, TEAM_MEMBER). Use when working on auth or permissions.
---

# JWT & RBAC Implementation Skill

## Steps
1. Hash passwords with `bcrypt.GenerateFromPassword(pw, 12)` and verify with `bcrypt.CompareHashAndPassword`.
2. Issue HS256 JWTs containing `user_id`, `tenant_id`, `role`, `exp`, `iat`.
3. In `AuthMiddleware`:
   - Parse Bearer token and validate signature/expiry.
   - Query user & tenant status in DB (reject if user inactive or tenant suspended).
   - Set `user_id`, `tenant_id`, `role` on Gin context.
4. In `RequireRoles(...)`: reject with `403 Forbidden` if context role is not in allowed list.
5. In Angular: attach token via `authInterceptor` and guard routes with `authGuard` + `roleGuard`.
