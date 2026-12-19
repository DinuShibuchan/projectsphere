---
description: Unit, integration, security, Angular, and E2E testing standards
---

# 08 - Testing & Quality Assurance

- Write tests alongside each feature; never defer all testing to Day 3.
- Backend tests must cover:
  - Unit tests for services, password/JWT utilities, and validators.
  - Integration tests for handlers, repositories, and transaction commit/rollback.
  - Security tests verifying 401 (unauthenticated), 403 (role escalation / cross-tenant access), and inactive tenant/user blocking.
- Frontend tests (`ng test`) must cover key components, reactive form validation, auth guard, and HTTP interceptor.
- Maintain at least one full-stack E2E workflow test verifying login -> project/task flow -> DB persistence.
- Never report a test as passing unless it was executed after the latest edit and observed passing.
