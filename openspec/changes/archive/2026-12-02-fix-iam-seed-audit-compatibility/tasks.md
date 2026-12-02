# Tasks

## 1. IAM seed compatibility

- [x] 1.1 Update the authoritative IAM seed audit snapshots and fix its conflicting aliases. Preserve outbox envelope/data, catalog assignments and numeric IDs, action metadata, transaction and rerun behavior. Adapt only the test loader digest/schema mapping; do not run the seed on any live database.
- [x] 1.2 Add the narrow legacy before/after projection at `AuditRecord.SafeItem`. Test all three seed actions, invalid field types or values, wrong markers and shapes, unexpected keys, and preserved strict decoding for ordinary records.

## 2. MVP 0 audit verification

- [x] 2.1 Verify identity, namespace ownership, exact search path and isolation before any writes. Use dedicated PostgreSQL with synthetic legacy snapshots, the updated authoritative seed, and runtime events. Verify fresh/reseed behavior, seed output compatibility, unchanged stored history and outbox, unfiltered/paged authorized audit, safe failure for invalid rows, and existing denial and snapshot invariants. Run normal and `-race` serially.
- [x] 2.2 Run the paired REST test against the aligned producer. Replace the expected blocker `503/DU` with a positive unfiltered `200/SS` assertion that includes seed records and preserves pagination; retain filtered and denial checks. Change the original producer acceptance case from blocked opt-in to routine regression only after passing. No API, TLS or CORS change.
- [x] 2.3 Run relevant unit, race, format, vet, build, strict OpenSpec and diff checks. Record actual commands, versions, counts and results in both backend evidence files and MVP 0 ledger C. Keep browser and any unverified history outside the audit PASS; no production claims or deployment.
