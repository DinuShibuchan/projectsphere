---
description: Database transaction boundaries and atomicity rules
---

# 07 - Database Transactions & Data Integrity

- Wrap every multi-step write operation in an Ent transaction (`WithTx`):
  - Tenant creation + initial `ORG_ADMIN` user + audit log.
  - Project creation + initial `project_members` + audit log.
  - Task creation/assignment + notification + audit log.
  - Attachment metadata creation + audit log (clean up disk file if commit fails).
- Always `defer tx.Rollback()` immediately after starting a transaction, and `tx.Commit()` only after all operations succeed.
- Do not wrap single independent read (`GET`) queries in transactions.
- Verify both commit and rollback paths in integration tests.
