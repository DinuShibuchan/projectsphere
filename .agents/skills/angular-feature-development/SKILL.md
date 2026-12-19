---
name: angular-feature-development
description: >-
  Build Angular standalone feature modules, reactive forms, Signals/RxJS state,
  lazy routes, guards, and SCSS styling for ProjectSphere. Use when adding or
  updating any Angular UI feature.
---

# Angular Feature Development Skill

## Steps
1. Define TypeScript interfaces in `frontend/src/app/core/models/` matching the backend DTOs.
2. Create or update an Angular injectable service in `core/services/` or `features/<feature>/services/` using `HttpClient` and strict return types.
3. Build standalone components (`standalone: true`) with:
   - Signal-based state (`loading`, `error`, `items`, `total`, `page`).
   - Reactive forms (`FormBuilder`, `Validators`) for create/edit dialogs.
   - Explicit loading, empty, error, and success UI states.
4. Register lazy-loaded routes in `app.routes.ts` protected by `authGuard` and `roleGuard`.
5. Style with responsive SCSS using shared design tokens (`_variables.scss`).
6. Validate with `npm run build` and `npm test` inside `frontend/`.
