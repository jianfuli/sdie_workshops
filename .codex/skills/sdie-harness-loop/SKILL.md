---
name: sdie-harness-loop
description: Apply the repository's SDIE/OpenSpec harness to non-trivial Gitea features, bug fixes, and behavior-preserving brownfield refactors, including dependency isolation and large-file decomposition. Use when Codex must maintain schema-tracked change artifacts, establish RED behavior or GREEN characterization evidence, implement narrow slices, and record UT, IT, E2E, build, and boundary evidence.
---

# SDIE Harness Loop

## Load Context

1. Read the root `AGENTS.md` and the nearest directory-level `AGENTS.md` for every file in scope.
2. Load `references/sdie.md` before planning.
3. Load `references/repo-map.md` before choosing ownership or editing source.
4. Load `references/testing.md` before classifying or running verification.
5. For `behavior-preserving-refactor`, also load `openspec/guides/brownfield-refactoring.md`.

## Use The OpenSpec Source Of Truth

1. Create or select a change with `openspec`.
2. Follow `openspec status --change <id>` and artifact instructions in dependency order.
3. Store all planning and evidence under the resolved `openspec/changes/<change-id>/` root.
4. Never create parallel `tasks/spec.md`, `tasks/plan.md`, or `tasks/todo.md` assets.
5. Keep proposal, specs, BDD, design, HLD, contract, executing plan, tasks, and verification aligned when evidence invalidates an assumption.

## Select The Work Loop

- For `feature` or `bugfix`, express the target behavior with a RED test or equivalent failing observation before implementation.
- For `behavior-preserving-refactor`, record a GREEN characterization baseline first. Freeze preserved behavior, compatibility surfaces, and the target dependency boundary. Use a failing boundary check when practical.
- Never fix behavior inside a behavior-preserving refactor. Record it as a risk or separate change.

## Implement And Evaluate

1. Choose the smallest MECE task with one responsibility and one verification path.
2. Implement the narrowest slice that obeys the frozen contract.
3. Run the smallest relevant check immediately, then broaden only after it passes.
4. Record exact commands, observed results, failures, and remaining risks in `verification.md`.
5. Return to Specification when validation fails; return to Design when the implementation cannot obey the boundary.

Classify evidence as UT, IT, E2E, build, static/boundary, or manual. Do not imply an unexecuted or blocked layer passed.

## Completion

- Confirm the six SDIE cross-checks in `references/sdie.md`.
- Confirm dependency boundaries and compatibility for refactors.
- Ensure the final response lists artifacts, tests, implementation files, commands, skipped layers, and environment-only failures.
