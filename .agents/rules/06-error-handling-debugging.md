---
description: Error handling and systematic debugging workflow
---

# 06 - Error Handling & Debugging

- Never ignore returned errors (`_ = ...` is forbidden for operations that can fail).
- Use typed domain errors (`ErrNotFound`, `ErrForbidden`, `ErrConflict`, `ErrValidation`, `ErrUnauthorized`) mapped centrally to HTTP 404, 403, 409, 400, 401.
- Follow the 7-step debugging process for every issue:
  1. Reproduce reliably.
  2. Identify affected layer (Angular / Gin / Service / Ent / PostgreSQL).
  3. Inspect logs and root cause.
  4. Explain why it occurred.
  5. Apply the minimal, targeted fix.
  6. Run tests to verify the fix.
  7. Check for regressions across related modules.
- Remove all temporary debug `fmt.Println` / `console.log` statements before committing.
