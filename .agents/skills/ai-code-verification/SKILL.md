---
name: ai-code-verification
description: >-
  Verify AI-generated or modified code for correctness, real APIs, type safety,
  transaction safety, and requirement alignment using AI_CODE_VALIDATION.md.
  Use before accepting any major generated module.
---

# AI-Generated Code Verification Skill

## Steps
1. Review generated files line-by-line against `AI_CODE_VALIDATION.md`.
2. Confirm all imports, Ent schema methods, Gin bindings, and Angular APIs exist and compile.
3. Confirm no placeholder TODOs, mock data, or invented features were introduced.
4. Run `go vet ./...`, `go test ./...`, and `npm run build` / `npm test` to prove compilation and behavior.
