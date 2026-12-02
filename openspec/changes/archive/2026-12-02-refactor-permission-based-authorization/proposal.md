# Proposal

## Why

`grpc-auth` already resolves effective permissions from multiple roles and authorizes ListUsers using `iam.user.read`. However, it cannot create configurable IAM roles; role management currently excludes the entire IAM application. Removing the separate REST ListUsers role gate alone would enable the seeded auditor, not custom IAM delegation.

## What Changes

- **MVP 0, grpc-auth:** Allow non-system custom roles in the active IAM application using existing `RoleService` creation, metadata/status and permission replacement contracts. Preserve protection of seeded, legacy and other system roles; do not relax protection for other system applications. Accept only existing same-application catalog permissions.
- Put explicit IAM delegation limits on `CreateRole`, `ReplaceRolePermissions`, `ChangeRoleStatus` and `GrantUserRoles` using current exact permissions in the existing locked transactions, not the caller's role identity. Preserve command, service, session, target and last-admin policies; no administrator override. Verify `ListUsers`, `GetUser`, `CreateUser` and negative direct RPC behavior against existing permission contracts.
- **External prerequisite:** [rest-orc companion change](../../../../../rest-orc/openspec/changes/archive/2026-12-02-refactor-permission-based-authorization/proposal.md) owns the REST ListUsers policy and HTTP compatibility. [Frontend change](../../../../../mini-frontend/openspec/changes/implement-authentication-and-access-control/proposal.md) owns browser gating. Neither duplicates producer policy.

## Capabilities

### Modified Capabilities

- `role-administration`: custom IAM role lifecycle and bounded IAM permission delegation without changing system roles.
- `user-role-assignment`: preserve existing command permission and target rules, adding IAM entitlement checks for newly activated assignments.

## Impact

- Existing role/user feature transactions and repository query/locking; unit, gRPC and PostgreSQL regression fixtures. No new authorization framework, RPC, permission identifiers, role-code renumbering, schema or seed change proposed. `api-contracts` remains owner of protobuf, safe error catalog and compatibility; reuse existing permission denial and unchanged wire shapes.
- Approval needed for the IAM-only delegation limits and compatibility impact on existing IAM grant operators; verify service namespace and approved non-admin test identities before live evidence. Business-app delegation behavior, CLM implementation, role/permission catalog CRUD, delete role, new UI and rollout operations are out of scope.
