# Reviewing Gosaz Changes

Review changed behavior in the context of the surrounding system, not only the diff lines. Read the PR requirements, [ARCHITECTURE.md](ARCHITECTURE.md), the relevant subsystem code and [docs/README.md](README.md). Treat documentation and roadmap entries as intent until verified against code and tests.

## Review scope

For large or cross-package changes, split the review by affected flow. Record the base and head revisions, files inspected, commands executed and unreviewed areas. Do not claim full coverage unless you recorded it. A review is read-only unless fixes are requested.

## Seven passes

1. Change map: list changed subsystems, entry points, exported APIs, configuration keys, schema or migration changes, dependencies, removed behavior and affected callers (including unchanged callers). State the concrete user need and non-goals.
2. End-to-end flows: trace each affected path with `file:line` references at every boundary. For runtime writes, follow route or CLI command, principal, authorization and object scope, parsing and validation, business operation, transaction, ORM and database constraints, error mapping, response and admin UI. Do not assume API, admin and CLI share the same service. Trace schema definition, AST parsing, code generation, consumer compilation, migration diff, apply, status and recovery separately.
3. Architecture and necessity: check package ownership, dependency direction, global state isolation, duplicated abstractions and extension boundaries. Keep shared schema facts separate from admin or API policy. Ask whether application-specific logic belongs in the framework and weigh the simpler alternative and maintenance cost of any new abstraction.
4. Names and public contracts: review package and file names, exported types and functions, HTTP routes, fields, tables, columns, CLI flags and config keys. Check terminology consistency, ambiguous booleans and accidental exports. Note compatibility and migration costs for renames without treating style preferences as correctness blockers.
5. Adversarial behavior: check invalid and boundary inputs, unauthenticated and unauthorized requests, retries and duplicates, concurrent writes, context cancellation, database errors, partial failures, rollback and existing data. Check for unbounded queries, N+1 patterns, swallowed errors, leaked internal error details and side effects executed before transaction commit. Compare API, admin and CLI paths where applicable.
6. Requirement-to-test evidence: map each affected requirement to test symbols, commands, environments and observed pass/fail/skip counts. Include failure paths, PostgreSQL versus SQLite differences, migration recovery and generated consumer compilation. Missing database infrastructure is a coverage gap, not a passing test. Distinguish static inspection from execution.
7. Synthesis: list merge blockers first, then non-blocking risks and architectural proposals (naming, placement, missing requirements or alternatives). End with a clear recommendation (merge, split, redesign, defer or remove) and note remaining uncertainty.

## Acceptance review

Implementation and acceptance are separate roles. The author of a capability (human or agent) writes tests for it, but another reviewer accepts it. Agreement between an implementation, its own tests and its own docs does not prove the external contract holds.

- Start from the requirement and the diff rather than the author's summary.
- Exercise the capability through its public surface: HTTP routes, CLI commands, generated code or exported Go APIs.
- Record at least one attempted counterexample per capability (such as an undeclared request field, a leaked error detail, an unauthorized write or an interrupted migration) and its observed result.
- Acceptance requires both that counterexample record and the pass-6 test evidence.

## Evidence record

For each reviewed flow, record:

- Requirement, actor, entry point and expected outcome
- Call chain with `file:line` or symbol references
- Authorization scope, business invariant, transaction owner and side effects
- Failure, retry, concurrency, rollback and existing-data cases checked
- Response and UI behavior, diagnostics and compatibility impact
- Commands run, results, inspection-only notes and unverified boundaries

| Requirement / flow | Test symbol and location | Command / environment | Result | Missing scenario |
| --- | --- | --- | --- | --- |
| Contract under review | Existing test or none | Exact command and prerequisites | Pass, fail, skip or not run | Follow-up needed |

A merge blocker states the trigger, execution path, violated contract, consequence and evidence. An architectural proposal states the current responsibility, why placement or necessity is questionable, a concrete alternative and trade-offs. Keep blockers and proposals separate.
