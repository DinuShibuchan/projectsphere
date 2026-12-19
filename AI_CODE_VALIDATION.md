# AI-Generated Code Validation Protocol

Before accepting any AI-generated or AI-modified code:
1. **Verify Imports & APIs**: Confirm every Go package, Ent method, Gin helper, and Angular API exists in the installed versions.
2. **Check Security**: Confirm no hardcoded secrets, no `tenant_id` trusted from client input, no missing `RequireRoles`, and no unsafe file paths.
3. **Check Error Handling & Transactions**: Confirm no ignored errors (`_ =`) and proper `defer tx.Rollback()` on multi-step DB writes.
4. **Compile & Static Analysis**: Run `go vet ./...`, `go build ./...`, and `npm run build`.
5. **Execute Tests**: Run relevant unit, integration, and security tests and inspect actual outputs.
