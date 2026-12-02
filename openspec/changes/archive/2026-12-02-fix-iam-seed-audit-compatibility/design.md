# Design

## Context

`AuditRecord.SafeItem` in `internal/repositories/domain/audit_read.go` maps stored rows before the registered audit handler serializes them. `SafeSnapshot` uses strict `decodeSafeJSON` in `snapshot.go`; broadening that shared allowlist would affect more than the historical audit reader. `docs/sql/user-management/02_seed_catalog.sql` currently reuses snapshot data in the outbox and has table aliases that shadow a PL/pgSQL record. The isolated baseline compensates for the alias conflict but does not hide the audit records.

## Goals / Non-Goals

- Return fresh and recognized historical IAM seed events with the current typed public snapshot. Preserve immutable history, authority checks in the primary snapshot, ordering, counts, cursors and error behavior.
- Do not modify the outbox contract, shared strict decoder, schema, wire/API, IAM grants or existing stored records. Do not run production seed or migrations.

## Decisions

1. **Fix the writer source.** In the authoritative IAM seed, separate audit snapshot construction from outbox payload data. For role create/update audit snapshots use the existing safe name/description/status fields; for mapping changes retain `permission_codes`. Keep before/after distinctions, actions, actor, request IDs, aggregate ID/version, transactional writes and outbox `data` unchanged. Resolve the shadowing aliases at the source. Update the synthetic loader's reviewed digest and remove its temporary alias rewrite; retain verified schema remapping only.
2. **Recognize legacy history only at audit read.** Match an absent user actor, `actor_service=database-migration`, `request_id=migration:iam-catalog-v1`, `target_type=role`, the seed's decimal target ID form, and the exact create/update/mapping action with its matching legacy before/after shapes. Legacy metadata audit snapshots contain `code`, `name`, `description`, `status`, `is_system`; creation has SQL NULL before. Legacy mapping changes contain only `permission_codes` before, and `code` plus `permission_codes` after. Validate the legacy fields' exact types and known IAM system-role codes (`iam.member`, `iam.platform_admin`, `iam.auditor`), matching code across metadata snapshots when both exist. Keep `is_system` as a validated historical boolean, not authority. Project only existing safe fields and run the existing safe validation. Match both snapshots as a pair; do not partially recover mixed or malformed shapes, normalize arbitrary fields, or query current role state to interpret history. Ordinary safe snapshots still take the existing strict path. Legacy historical data stays intact in storage.
3. **Prove the real path.** Keep an explicit synthetic legacy fixture reproducing both role and mapping shapes, alongside fresh official seed and runtime events. Exercise authorized unfiltered and cursor-paged reads, denied callers, malformed and additional fields, wrong legacy markers/actions, and unchanged stored rows. Restore the paired REST audit assertion to `200/SS` with record checks; remove the known-blocker opt-in only once its positive check passes routinely.

## Risks / Trade-offs

- Row markers are classification inputs, not authenticated provenance. The narrow shape and typed projection are still required, including when markers match. Never output raw fields or silently drop a candidate row.
- The optional CLM seed has a different marker and shape (`application_code` is another non-allowlisted field). It stays out of scope; any requirement to read that history needs a separately reviewed, equally narrow policy.
- An older producer can still reject legacy rows; this design does not qualify mixed-version deployments or prove what exists in live storage.
