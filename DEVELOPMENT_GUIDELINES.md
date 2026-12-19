# ProjectSphere Development Guidelines

1. **Stack Adherence**: Angular (standalone, TypeScript, SCSS, Reactive Forms, Signals/RxJS) + Go (Gin, Ent ORM) + PostgreSQL + Docker Compose + GitHub Actions.
2. **Layer Boundaries**:
   - Backend: `handler -> service -> repository -> ent`. Handlers never query Ent directly; repositories never contain HTTP logic.
   - Frontend: `feature component -> service -> HttpClient (+ authInterceptor)`. Components delegate API calls and business state to services.
3. **Configuration**: All secrets and environment settings (`DB_DSN`, `JWT_SECRET`, `UPLOAD_DIR`, `CORS_ORIGINS`, `PORT`) come from environment variables; `.env` is gitignored and `.env.example` documents defaults.
4. **Error Handling**: Every error is checked and mapped to a consistent JSON error payload without exposing stack traces or SQL internals.
5. **Security**: Passwords use bcrypt (cost >= 12); JWTs carry `user_id`, `tenant_id`, `role`; `tenant_id` is always derived server-side; attachments use UUID filenames outside static serving.
6. **Incremental Delivery**: Build one stage at a time, test it, and update `docs/PROJECT_IMPLEMENTATION_AND_LEARNING_GUIDE.md` before moving on.
