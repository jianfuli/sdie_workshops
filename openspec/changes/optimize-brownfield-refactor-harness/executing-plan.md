# Executing Plan

## Sequence

- [x] Confirm spec, BDD, HLD, and APL contract are aligned
- [x] Extend schema instructions and templates without changing artifact IDs
- [x] Add the brownfield refactoring guide and repository rules
- [x] Update `sdie-harness-loop` and remove duplicate template assets
- [x] Validate schema, Skill, compatibility, and stale path removal
- [x] Forward-test the workflow with `isolate-mailer-sender`
- [x] Capture verification evidence

## Work Loop

1. Characterize the current schema and Skill behavior.
2. Move one source of truth into the OpenSpec schema or guide.
3. Verify schema/Skill validity and search for stale references.
4. Feed discrepancies back into the artifacts before continuing.

## Parallel Slices

| Slice | Owner | Inputs | Output | Evidence |
| --- | --- | --- | --- | --- |
| Schema/templates | specification | spec, compatibility table | updated sdie-driven assets | schema validation |
| Skill/references | engineering | workflow contract | concise Skill and portable references | quick validation, rg |
| Forward test | test | updated Harness | Mailer change assets | OpenSpec validation |

## Integration Points

- Schema instructions and templates must use the same field names.
- Skill references must point to schema and guides, never copy their templates.
- Mailer change must be created only after the updated schema validates.

## Remaining Risks

- OpenSpec CLI validates shape but cannot prove the instructions are followed; the Mailer trial closes that gap.
- Full Skill forward-testing is coupled to completing the second change and will be recorded in both verification files.
