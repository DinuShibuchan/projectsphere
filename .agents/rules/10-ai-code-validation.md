---
description: AI-generated code validation and verification protocol
---

# 10 - AI-Generated Code Validation

- Never accept generated code without reading and verifying it against `AI_CODE_VALIDATION.md`.
- Verify all package imports, Ent schema methods, Gin bindings, and Angular APIs are real and non-deprecated.
- Run `go vet ./...`, `go test ./...`, and `ng build` / `ng test` after major changes.
- Confirm SQL/Ent queries include `tenant_id` scoping and proper error handling.
