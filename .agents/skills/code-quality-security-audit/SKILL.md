---
name: code-quality-security-audit
description: >-
  Perform stage-end code quality, SOLID, error handling, and security audits
  against CODE_REVIEW_CHECKLIST.md. Use after completing each major module.
---

# Code Quality & Security Audit Skill

## Steps
1. Check `CODE_REVIEW_CHECKLIST.md` item by item.
2. Run `gofmt -l .` and `go vet ./...` in `backend/`.
3. Audit for:
   - Ignored errors, duplicated logic, unused imports/vars, hardcoded secrets.
   - Missing `tenant_id` filters or missing `RequireRoles` middleware.
   - Raw DB errors or sensitive fields (`password_hash`) in responses.
   - Unsafe file upload paths or missing MIME/size checks.
4. Fix any findings before advancing to the next stage.
