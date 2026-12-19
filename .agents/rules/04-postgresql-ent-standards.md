---
description: PostgreSQL and Ent ORM schema, constraint, index, and migration standards
---

# 04 - PostgreSQL & Ent Database Standards

- Define all entities in `backend/ent/schema/` using UUID primary keys (`uuid.UUID`).
- Enforce referential integrity with explicit Ent edges (`edge.To`, `edge.From`) and foreign keys.
- Enforce global uniqueness on `users.email` and `tenants.slug`, and composite uniqueness on `project_members(project_id, user_id)`.
- Add composite indexes matching query patterns (e.g., `(tenant_id, status)`, `(tenant_id, assignee_id, status)`, `(tenant_id, user_id, is_read)`).
- Never run unindexed full-table scans on tenant-owned tables; always filter by `tenant_id` first.
- Use versioned/deterministic schema migrations and verify them against PostgreSQL before committing.
