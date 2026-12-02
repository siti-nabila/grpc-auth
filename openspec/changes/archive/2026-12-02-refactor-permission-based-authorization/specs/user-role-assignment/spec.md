# user-role-assignment Delta

## MODIFIED Requirements

### Requirement: Grant activates an eligible role set without creating application access

For `/user.v1.UserService/GrantUserRoles`, each IAM role that would become ACTIVE for the target SHALL confer only permissions currently effective for the actor from registered active mappings; the actor SHALL also hold the existing exact command permission. Check the whole batch under existing ordered locks, including self-targets and system-role assignments, before any activation. An unheld entitlement SHALL return PERMISSION_DENIED without successful effects. Non-IAM delegation, already-active no-ops and authorized retained replay use existing rules.

GrantUserRoles SHALL require a nonempty role_ids input of at most20 entries,
deduplicate and sort valid positive INTEGER-compatible IDs as a set, trimmed
reason 3–500 characters, present positive int64-compatible expected_user_version,
and exactly one valid nonempty idempotency-key metadata value at most200
characters. A new command SHALL compare the current target entity version before
business/no-op decisions. Target SHALL be nondeleted ACTIVE, each role and its
application ACTIVE, and business application access ACTIVE for the target.
IAM role assignment SHALL not require IAM application access; system-role metadata
protection SHALL not forbid otherwise authorized assignment. Unknown roles or any
invalid entry SHALL fail the whole batch. Grant SHALL create one pair or reactivate
its existing REVOKED row, preserving pair identity, recording current grant source
and clearing obsolete revocation metadata. Existing eligible ACTIVE pairs SHALL
remain unchanged. Grant SHALL NOT create application-access records or assign
roles omitted from the request. changed_role_ids SHALL be sorted unique actual
transitions; any effective batch SHALL increment user version once.

#### Scenario: Several roles are granted including a revoked pair
- **WHEN** an authorized request with current version contains eligible new, revoked and already-active role pairs
- **THEN** exactly the new/revoked pairs become ACTIVE, revoked pair IDs are reused, unchanged pair provenance remains and user version advances once

#### Scenario: One role fails eligibility
- **WHEN** one requested role is unknown/disabled, its application is disabled, business app access is absent/revoked or the target is not ACTIVE
- **THEN** the documented NOT_FOUND/FAILED_PRECONDITION error rejects the entire batch without partial assignment or successful persistence

#### Scenario: Administrator assigns a system IAM role
- **WHEN** an actor with exact grant permission assigns an ACTIVE registered IAM role to an ACTIVE target without IAM application access
- **THEN** assignment is allowed when the actor also holds every active mapping on the newly assigned IAM role, without editing the protected role or creating app access

#### Scenario: Batch input or expected version is invalid
- **WHEN** role_ids is empty, has more than20 submitted entries, contains invalid IDs, reason/key/presence is invalid or a new request has stale version
- **THEN** validation or VERSION_CONFLICT/ABORTED returns before successful effects, including stale requests that otherwise appear to be no-ops

#### Scenario: Concurrent requests grant the same pair
- **WHEN** two physical connections grant the same target role using identical or different scoped keys
- **THEN** ordered exclusion and unique-pair enforcement prevent duplicate assignments or batch events, and retries follow original replay or current version/no-op rules

#### Scenario: Explicit grant would confer authority not held by actor
- **WHEN** a valid actor holds the role grant key but an IAM role in the activation batch has a registered active permission the actor does not hold
- **THEN** the entire new command is denied for the same reason for self or another target, with no assignment, version, success audit, outbox or keyed success changes.
