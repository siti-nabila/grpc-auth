## Why

An authorized Auditor cannot list unfiltered history on the isolated MVP 0 baseline: the IAM seed writes `code` and `is_system` into snapshots rejected by the typed audit reader. Filtering to runtime-generated records does not satisfy acceptance C.

## What Changes

- Make the authoritative IAM seed emit compatible audit snapshots and correct its conflicting PL/pgSQL table aliases. Keep the fixed grants, role identities, audit metadata, outbox payload and transaction semantics.
- Read only the exact recognized legacy IAM seed snapshot shapes as typed safe audit history. Do not rewrite, omit or reclassify stored records; retain failure for every unrecognized or invalid snapshot.
- Verify fresh and historical IAM seed variants plus runtime events through the registered audit RPC and the actual REST adapter on disposable PostgreSQL.

## Capabilities

### Modified Capabilities

- `audit-log-reads`: project known historical IAM catalog seed snapshots into the existing allowlist without changing the wire contract or general fail-closed behavior.

## Impact

- `grpc-auth` owns `/audit.v1.AuditService/ListAuditLogs`, the authoritative IAM seed script and its PostgreSQL fixture. `rest-orc` verifies existing `GET /api/v1/audit-logs` end to end; no REST contract change.
- No production SQL execution, migration, data rewrite, reseed, contract regeneration, permission change, deploy or live-data inspection. The optional CLM role seed is a separate script and is not covered by the IAM exception; if its history is required, review separately.
- This addresses the audit portion of MVP 0 acceptance only. Browser verification is tracked by `rest-orc` change `verify-mvp0-browser-over-trusted-https`.
