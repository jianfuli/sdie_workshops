# SDIE Reference

SDIE connects Specification, Design, Implementation, and Evaluation for mature software. The Harness supplies constraints before action and evidence after action.

## Change Types

| Type | Starting evidence | Completion signal |
| --- | --- | --- |
| `feature` | RED acceptance or behavior test | New behavior passes |
| `bugfix` | RED reproduction | Reproduction and regression tests pass |
| `behavior-preserving-refactor` | GREEN characterization baseline | Baseline stays green and target boundary passes |

## Work Loop

1. Load the focused spec, design, contract, source, adjacent tests, and current failures.
2. Select one MECE task and its expected evidence.
3. Produce one artifact or implementation slice.
4. Run the narrowest meaningful verification.
5. Write the result to `verification.md` and loop back when evidence disagrees.

For behavior-preserving refactors, repeat Characterize, Move, Verify. Keep behavior repair in a separate change.

## Six Cross-Checks

| Cross-check | Evidence |
| --- | --- |
| Business Analysis x Technical Design | Domain model and design semantics agree |
| Business Analysis x Engineering Implementation | A vertical slice proves feasibility |
| Business Analysis x Quality Verification | BDD or acceptance evidence covers intent |
| Technical Design x Engineering Implementation | Implementation obeys the frozen contract |
| Technical Design x Quality Verification | Contract or boundary checks prove the design |
| Engineering Implementation x Quality Verification | UT, IT, E2E, build, and static evidence match scope |

## Invariants

- Use only artifacts tracked by the repository's `sdie-driven` schema.
- Give every task one responsibility and one verification path.
- Record only executed commands as evidence.
- Separate environment failures from product failures.
- Update Specification or Design before continuing when an assumption is disproved.
