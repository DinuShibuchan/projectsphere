---
description: Idiomatic Go and Gin REST API development standards
---

# 03 - Go & Gin Backend Standards

- Follow idiomatic Go conventions (`gofmt`, `go vet`, clear package names, explicit error returns).
- Pass `context.Context` as the first parameter to all service and repository methods.
- Bind and validate all JSON/query/path inputs via Gin + `validator` struct tags; return `400 Bad Request` with structured field errors on invalid input.
- Use a consistent JSON response envelope (`{ "data": ..., "meta": ... }` or `{ "error": { "code": ..., "message": ... } }`).
- Never return raw database errors or stack traces to clients; map internal errors to safe messages and log full details server-side via structured logging (`slog`).
- Keep configuration in environment variables loaded via `internal/config/`; never hardcode secrets or credentials.
- Document every endpoint with Swaggo (`@Summary`, `@Tags`, `@Security BearerAuth`, `@Param`, `@Success`, `@Failure`, `@Router`).
