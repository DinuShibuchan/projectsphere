---
name: debugging-root-cause-analysis
description: >-
  Systematic 7-step debugging and root-cause analysis workflow for Go, Ent,
  PostgreSQL, Docker, and Angular issues. Use whenever an error, failed test,
  or unexpected runtime behavior occurs.
---

# Debugging & Root-Cause Analysis Skill

## Steps
1. **Reproduce**: Run the exact failing command, test, or HTTP request.
2. **Isolate Layer**: Determine whether failure is in Angular UI, HTTP/Interceptor, Gin Middleware, Handler, Service, Ent Repository, or PostgreSQL.
3. **Inspect Root Cause**: Read structured logs, DB constraints, or stack traces; never guess or apply random patches.
4. **Explain**: State clearly why the bug happened.
5. **Fix**: Apply the minimal, clean fix at the root-cause layer.
6. **Verify**: Re-run the failing test and related test suites.
7. **Document**: Record notable bugs and fixes in `docs/PROJECT_IMPLEMENTATION_AND_LEARNING_GUIDE.md`.
