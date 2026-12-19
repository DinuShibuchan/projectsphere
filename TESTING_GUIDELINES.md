# ProjectSphere Testing Guidelines

1. **Test Pyramid**:
   - **Unit Tests**: Password hashing, JWT generation/parsing, validation helpers, service business rules, Angular forms & services.
   - **Integration Tests**: Gin handlers + Ent repositories against PostgreSQL (or isolated test DB), including transaction commit and rollback verification.
   - **Security Tests**: Unauthenticated (401), cross-tenant access (403/404), role escalation (403), deactivated user/tenant rejection (401/403), attachment path/tenant authorization.
   - **E2E Workflow**: Login -> Create/View Project -> Create/Assign Task -> Update Status & Comment -> Verify DB state.
2. **Execution Commands**:
   - Backend: `cd backend && go test -v ./...`
   - Frontend: `cd frontend && npm test -- --watch=false --browsers=ChromeHeadless`
3. **Honesty Rule**: Only report tests as passing when actually executed after the latest edit with observed passing output.
