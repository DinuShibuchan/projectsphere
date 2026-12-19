---
description: Authentication, RBAC, and strict multi-tenant security rules
---

# 05 - Auth, RBAC & Multi-Tenant Security

- Hash all passwords using `golang.org/x/crypto/bcrypt` (cost >= 12); never log or return `password_hash`.
- Sign JWTs with HS256 using `JWT_SECRET` from environment config, containing `user_id`, `tenant_id` (nullable for `SUPER_ADMIN`), `role`, `exp`, and `iat`.
- Never trust `tenant_id`, `role`, or `user_id` supplied by the frontend in headers, query params, or JSON bodies; always extract them from the authenticated Gin context.
- Auth middleware must verify both user `is_active == true` and (for tenant users) `tenant.status == ACTIVE` against the database/context.
- `SUPER_ADMIN` manages tenants and platform settings only; `SUPER_ADMIN` must NOT access tenant business records (projects, tasks, comments, attachments).
- Every tenant-scoped repository query and mutation MUST include a `tenant_id` predicate. Return `404` or `403` when a record belongs to another tenant.
- Uploaded task attachments must be stored with UUID filenames outside public static routes and served only via authenticated, tenant-verified download handlers.
