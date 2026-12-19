---
name: technical-documentation
description: >-
  Maintain ProjectSphere README.md, architecture/ER diagrams, Swagger docs, and
  docs/PROJECT_IMPLEMENTATION_AND_LEARNING_GUIDE.md synchronized with actual
  code. Use after every major stage.
---

# Technical Documentation Skill

## Steps
1. Update `docs/PROJECT_IMPLEMENTATION_AND_LEARNING_GUIDE.md` with:
   - Exact file paths, function names, and architecture notes for the completed stage.
   - Implementation status (`Implemented & Tested`, `Implemented (Pending Test)`, `Partial`, `Pending`).
   - Beginner-friendly technical explanations and evaluator Q&A.
2. Regenerate Swagger docs if API routes/DTOs changed.
3. Verify `README.md` setup commands match actual `docker-compose.yml`, `.env.example`, and scripts.
