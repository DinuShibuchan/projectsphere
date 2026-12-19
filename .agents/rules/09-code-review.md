---
description: Continuous code review and quality assurance checklist
---

# 09 - Code Review & Quality Assurance

- Review every completed module against `CODE_REVIEW_CHECKLIST.md` before moving to the next stage.
- Verify no duplicated logic, dead code, unused imports, or leaked secrets exist.
- Verify every new API endpoint enforces auth, RBAC, and tenant isolation.
- Verify every new UI route/action matches backend permissions and handles error/empty states.
- Fix root causes rather than patching symptoms.
