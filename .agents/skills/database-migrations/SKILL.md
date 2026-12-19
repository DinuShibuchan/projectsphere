---
name: database-migrations
description: >-
  Manage PostgreSQL schema initialization, Ent auto-migration/versioned SQL
  migrations, and seed scripts for ProjectSphere. Use when applying or verifying
  database schema changes.
---

# Database Schema & Migration Management Skill

## Steps
1. Ensure PostgreSQL is running via `docker compose up -d postgres` and healthy.
2. Review Ent schema changes in `backend/ent/schema/` for destructive drops or non-null additions without defaults.
3. Run `go generate ./ent` and verify schema migration on startup or via `cmd/migrate` (`client.Schema.Create(ctx)` with FK/index checks).
4. Inspect PostgreSQL tables, indexes, and constraints using `psql` (`\dt`, `\d+ table_name`).
5. Never run destructive migrations without documenting the impact in `docs/PROJECT_IMPLEMENTATION_AND_LEARNING_GUIDE.md`.
