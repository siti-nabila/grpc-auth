## MODIFIED Requirements

### Requirement: Additive contract returns only typed safe audit history

`api-contracts` SHALL continue to own the audit v1 source/generated contract. `ListAuditLogsRequest` SHALL retain query=1 PageQuery and filter=2 AuditLogFilter. Filter SHALL retain actor_user_id=1 optional uint64, actor_service=2 string, action=3 string, target_type=4 string, target_id=5 string, occurred_from=6 Timestamp and occurred_before=7 Timestamp. Response SHALL retain items=1 repeated AuditLogItem, meta=2 PageMeta and next_cursor=3 string.

AuditLogItem SHALL retain id=1 uint64, actor_user_id=2 optional uint64, actor_service=3 optional string, action=4 string, target_type=5 string, target_id=6 string, safe_before=7 AuditSnapshot, safe_after=8 AuditSnapshot, reason=9 optional string, request_id=10 optional string, trace_id=11 optional string and occurred_at=12 Timestamp. Both historical actor fields SHALL be preserved when stored. Nullable actor/metadata fields, absent snapshots and present empty snapshots SHALL remain distinguishable, and timestamps SHALL represent UTC instants.

AuditSnapshot SHALL expose only version=1 int64, status=2 string, name=3 optional string, description=4 optional string, address=5 optional string, phone=6 optional string, role_ids=7 repeated uint64, permission_codes=8 repeated string, application_id=9 uint64, session_id=10 string, reason_code=11 string and no_op=12 bool. No raw JSON/map, credential/password/hash/token/header, arbitrary request payload, private database error or stack trace SHALL appear. Session identifiers SHALL remain descriptive historical IDs and SHALL NOT authorize session administration.

Invalid stored data, malformed/nonobject/null JSON in non-NULL snapshots or unknown snapshot keys SHALL suppress the entire page with safe UNAVAILABLE, never a raw fallback or silent row removal. The sole compatibility exception SHALL recognize the historical IAM role catalog seed's exact row markers and legacy before/after shapes defined below, projecting only known safe fields without changing storage, records returned, query semantics or authorization. New IAM seed audit records SHALL use the typed allowlist directly. Outbox payloads SHALL retain their existing format.

#### Scenario: Nullable actors and snapshots are returned

- **WHEN** stored records contain service-only/user-only/both actors, optional metadata, SQL NULL snapshots or valid empty safe objects
- **THEN** the response preserves distinctions and maps only the bounded typed allowlist

#### Scenario: Authorized history includes known legacy IAM seed records

- **WHEN** an unrestricted authorized `iam.audit.read` caller invokes `/audit.v1.AuditService/ListAuditLogs` and the candidate page contains legacy IAM seed rows with no actor_user_id, actor_service `database-migration`, request_id `migration:iam-catalog-v1`, target_type `role` and a canonical positive INTEGER target ID
- **AND** action `iam.role.created.v1` has SQL NULL before and a legacy role snapshot after, action `iam.role.updated.v1` has legacy role snapshots on both sides, or action `iam.role.permissions_changed.v1` has only permission_codes before and code plus permission_codes after
- **THEN** legacy role snapshots consist of code, name, nullable description, status and boolean is_system; code matches a known IAM system role and agrees across both snapshots where present
- **AND** only the existing safe fields are returned, with original event identity, actor, metadata, ordering, totals, cursor and snapshot presence; stored history is not modified

#### Scenario: Historical snapshot contains an unexpected secret field

- **WHEN** a candidate page contains malformed snapshot JSON, an unknown field such as access_token, an invalid field type/value, or a legacy field outside the exact recognized row markers and snapshot pair
- **THEN** the whole call returns redacted UNAVAILABLE without field, partial rows or raw JSON in the response, log or error, even if some legacy markers match
