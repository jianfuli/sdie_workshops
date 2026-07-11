---
name: coding-standards
description: Gitea repository coding standards for scoped changes, readability, dependency discipline, generated files, locales, and final diff review.
metadata:
  origin: codex-gitea
---

# Gitea Coding Standards

Use this skill for cross-cutting code quality guidance in this repository. Use
more specific skills for Go, Vue/frontend, API, database, security, or testing
details.

## Baseline Principles

- Read nearby code before editing and follow local patterns.
- Prefer simple, explicit code over clever abstractions.
- Keep patches scoped to the requested behavior.
- Avoid opportunistic refactors and formatting churn.
- Add abstractions only when they remove real duplication or match an existing
  project pattern.
- Preserve existing user or generated changes unless the task requires touching
  them.

## Repository Discipline

- Do not update dependency files unless the task requires it.
- Do not manually edit non-English locale files unless explicitly requested.
- Update generated files only when the related source change requires it.
- Avoid broad changes in public assets, templates, or snapshots without a clear
  behavioral reason.
- New Go files should include the standard Gitea copyright header.

## Review Checklist

- Is the change minimal and placed in the right package or layer?
- Are errors handled with useful context?
- Are authorization, visibility, and repository/user ownership boundaries
  preserved?
- Are tests added or updated for changed behavior?
- Are generated files, locales, and dependency files either untouched or
  intentionally changed?
- Does the final response name the validation that was run?
