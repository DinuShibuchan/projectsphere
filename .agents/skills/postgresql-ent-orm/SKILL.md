---
name: postgresql-ent-orm
description: >-
  Design and update Ent ORM schemas, edges, constraints, indexes, and
  transaction helpers for PostgreSQL in ProjectSphere. Use when adding or
  modifying database entities or queries.
---

# PostgreSQL & Ent ORM Development Skill

## Steps
1. Create or update the schema in `backend/ent/schema/<entity>.go`:
   - Use `uuid.UUID` primary keys.
   - Define `tenant_id` field & edge for all tenant-owned entities.
   - Add `Unique()` and `Indexes()` matching query filters.
2. Run Ent code generation: `go generate ./ent` from `backend/`.
3. Implement repository methods accepting `context.Context` and `tenantID uuid.UUID`.
4. For multi-step mutations, use `repository.WithTx(ctx, client, fn)` with `defer tx.Rollback()`.
5. Verify generated code compiles cleanly with `go build ./...`.
