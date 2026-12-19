---
name: multi-tenant-security-validation
description: >-
  Audit and test strict tenant isolation, ownership checks, and cross-tenant
  access prevention in ProjectSphere. Use when building or reviewing any
  tenant-scoped API or query.
---

# Multi-Tenant Security Validation Skill

## Steps
1. Confirm `tenant_id` is read exclusively from authenticated Gin context (never from request body/query/headers).
2. Confirm every Ent query/update/delete on tenant-owned tables includes `Where(<entity>.TenantID(tenantID))`.
3. Confirm `SUPER_ADMIN` routes cannot read/write tenant business records (projects, tasks, comments, attachments).
4. Write security tests attempting:
   - Tenant A user reading/updating/deleting Tenant B project or task -> expect `404` or `403`.
   - `TEAM_MEMBER` creating projects or assigning tasks -> expect `403`.
   - Suspended tenant user logging in or using an existing JWT -> expect `401`/`403`.
