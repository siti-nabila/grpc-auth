# Tasks

Implementation requires explicit approval of scope, IAM delegation limits and compatibility. The [central acceptance ledger](../../../../../mini-frontend/openspec/changes/implement-authentication-and-access-control/authorization-discovery.md) owns A–I evidence. No tasks are complete during planning.

See [verification evidence for the approved isolated IAM baseline](evidence.md).

## 1. Producer policy

- [x] 1.1 Verify the approved isolated PostgreSQL baseline: registered IAM mappings, system flags for default and legacy roles, existing Member invariant, active platform-admin recovery and distinct numeric role allocations. Record drift as BLOCKED or propose a separately approved migration; do not reseed or renumber.
- [x] 1.2 Extend the existing role lifecycle to eligible non-system IAM roles and add locked IAM delegation checks to create-with-mappings, newly added/restored mappings and enabling roles. Preserve method/session/namespace, catalog scope, current permission before replay, version ordering and atomic persistence.
- [x] 1.3 Bound newly active IAM role assignments to the actor's current effective grants and explicit command permission, including self and protected-role assignment. Keep batch atomicity, target eligibility, recovery invariants and existing non-IAM behavior.

## 2. Verification and handoff

- [x] 2.1 Add focused producer, handler and direct RPC tests for custom non-admin read/detail/create, DTO/field mask privilege isolation, audited delegation, same permissions across role identities, registered codes only, companion command grants and denied current authority (A–H).
- [x] 2.2 Verify both normal and race-enabled dedicated PostgreSQL suites with controlled connections/barriers. Cover overlapping role sources, permission loss after commit, stale/replay/concurrent IAM operations, self-inactivation, last-admin across revoke/status, no-op and atomic audit/outbox/result rollback (E, G–I). No shared/live DB mutation.
- [x] 2.3 Run gofmt checks, focused tests, `go test ./...`, `go vet ./...`, applicable `-race` and build checks, strict OpenSpec validation and diff whitespace checks. Record exact environment, commands, counts, expected/actual outcomes and blockers. Qualify REST companion and frontend MVP 2–3 only after both backend boundaries pass; deployment remains outside this change.
