---
name: unit-integration-testing
description: >-
  Write and run Go unit, integration, security, and Angular component/service
  tests for ProjectSphere. Use during and after implementing any backend or
  frontend module.
---

# Unit & Integration Testing Skill

## Steps
1. Backend unit tests: test services, JWT/bcrypt helpers, and DTO validation in `*_test.go`.
2. Backend integration tests: use `httptest` against Gin router + test database to verify handlers, transactions (commit & rollback), RBAC, and tenant isolation.
3. Run backend tests: `go test -v ./...` in `backend/`.
4. Frontend tests: test reactive forms, services (`HttpTestingController`), guards, and components in `*.spec.ts`.
5. Run frontend tests: `npm test -- --watch=false --browsers=ChromeHeadless` in `frontend/`.
6. Report only actually observed pass/fail counts.
