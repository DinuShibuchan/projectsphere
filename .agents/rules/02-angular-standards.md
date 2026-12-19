---
description: Angular 19+ standalone components, TypeScript, SCSS, Signals, and RxJS standards
---

# 02 - Angular Development Standards

- Use standalone components only; never introduce NgModules unless explicitly required by a third-party library.
- Enable and respect strict TypeScript typing (`strict: true`); avoid `any` and use explicit interfaces in `core/models/` for all API payloads.
- Use Reactive Forms (`FormBuilder`, `Validators`) for all user inputs, displaying field-level validation errors.
- Use Angular Signals for local/shared synchronous state and RxJS for HTTP/async streams; always clean up subscriptions (`takeUntilDestroyed` or `async` pipe).
- Use `HttpInterceptorFn` for attaching Bearer JWTs and handling 401/403/5xx errors centrally.
- Every list/detail view must handle **loading**, **success**, **empty**, and **error** states cleanly.
- Maintain responsive SCSS across desktop, tablet, and mobile breakpoints using shared CSS variables.
