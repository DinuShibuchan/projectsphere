# ProjectSphere Code Review Checklist

- [ ] **Requirements**: Matches official assessment spec and approved architectural decisions (Super Admin-only tenant creation, globally unique emails, local UUID attachment storage, GitHub Actions, Docker PostgreSQL).
- [ ] **Architecture**: Strict separation of Handler / Service / Repository / DTO / Middleware (Go) and Core / Shared / Feature (Angular).
- [ ] **Multi-Tenancy**: Every tenant-owned query/mutation filters by `tenant_id` from authenticated context; `SUPER_ADMIN` blocked from tenant business records.
- [ ] **RBAC**: Route middleware (`RequireRoles`) and service-level ownership checks enforced on backend; route guards enforced on frontend.
- [ ] **Transactions**: Multi-step writes wrapped in `WithTx` with `defer tx.Rollback()`.
- [ ] **Validation & Errors**: DTO validation tags present; domain errors mapped to proper HTTP status codes (400, 401, 403, 404, 409, 500); no raw DB errors leaked.
- [ ] **Code Quality**: `gofmt` clean, `go vet` clean, no unused imports/variables, no hardcoded secrets, no `TODO`/placeholder logic.
- [ ] **Tests & Docs**: Automated tests added and executed; `PROJECT_IMPLEMENTATION_AND_LEARNING_GUIDE.md` updated.
