# role-administration Delta

## MODIFIED Requirements

### Requirement: Role mutations require exact current authority and protected system roles

`/role.v1.RoleService/CreateRole` SHALL require `iam.role.create`;
`/role.v1.RoleService/UpdateRole` and `/role.v1.RoleService/ChangeRoleStatus`
SHALL require `iam.role.update`; `/role.v1.RoleService/ReplaceRolePermissions`
SHALL require `iam.role.permission.update`. Every method SHALL require TLS,
verified method/namespace-allowed service and ACTIVE nonrestricted user/session.
Actor SHALL come only from verified principal. Current authority SHALL be
rechecked under shared ordered locks before target disclosure, replay or write.
System roles, including protected default and legacy IAM roles, and roles of other system applications SHALL reject metadata/status/permission mutations even for nominal no-ops. A non-system custom role in IAM SHALL remain eligible under the same version, lock and status rules and the explicit IAM delegation requirements. Caller role names, IDs or numeric codes SHALL NOT bypass permission or protection. Dependency failure SHALL remain
UNAVAILABLE, with deadline/cancellation mapping preserved.

#### Scenario: Caller lacks one exact permission
- **WHEN** a valid caller attempts ReplaceRolePermissions with iam.role.update but without iam.role.permission.update
- **THEN** PERMISSION_DENIED occurs without target detail, replay or successful mutation

#### Scenario: Restricted service or user attempts management
- **WHEN** the service method/namespace is disallowed, credentials/session are invalid or the user is restricted
- **THEN** applicable authentication/permission denial occurs before business effects

#### Scenario: Administrator attempts an IAM legacy or system no-op
- **WHEN** an otherwise authorized actor edits metadata, changes status or replaces permissions of a protected role, even with identical values
- **THEN** SYSTEM_ROLE_PROTECTED/FAILED_PRECONDITION leaves role, mappings, users and credentials unchanged

#### Scenario: Actor privilege changes before lock recheck
- **WHEN** actor status/session/contributing permission changes after initial verification and before locked recheck
- **THEN** stale authority cannot mutate the target or disclose a retained result

### Requirement: CreateRole atomically creates a uniquely coded custom business role

CreateRole SHALL accept an existing ACTIVE nonsystem business application_code or the existing ACTIVE IAM application,
canonical lower-case code matching that application's namespace, a trimmed
nonempty name at most 50 characters, optional description at most 100 characters,
and a final set of registered permission_codes from that application. Code SHALL
be at most 100 characters and match the stored two-segment role-code grammar;
malformed or wrong-prefix codes SHALL be rejected, not silently rewritten.
Empty permission sets SHALL be allowed; duplicate codes SHALL be deduplicated.
Creation SHALL produce ACTIVE, is_system=false, version=1, actual timestamps,
and a database-allocated unique positive INTEGER-compatible numeric role_code.
It SHALL NOT assign the role, grant application access or create credentials.
Global string-code uniqueness SHALL survive concurrency; safe response SHALL
preserve string code and numeric role_code as distinct fields.

#### Scenario: Administrator creates an empty custom role
- **WHEN** an authorized actor submits a unique valid business role with an empty permission set and required key
- **THEN** one ACTIVE version-one role with no mappings is returned without user assignment or credential changes

#### Scenario: Permission set contains duplicates or another namespace
- **WHEN** permission codes repeat, are unknown or belong to another application
- **THEN** duplicates represent one mapping each, while unknown or cross-application entries reject the entire command with INVALID_PERMISSION_SET/INVALID_ARGUMENT

#### Scenario: Application or code is unsuitable
- **WHEN** application is missing, disabled, a system application other than IAM, code prefix is wrong, or code/name/description violates bounds
- **THEN** the documented catalog/validation failure commits no role, mapping or saved success result

#### Scenario: Two requests compete for the same code
- **WHEN** independent authorized creation commands target the same canonical string code
- **THEN** at most one role is created; contention returns RESOURCE_BUSY/ABORTED or the later duplicate returns ALREADY_EXISTS, without partial persistence

## ADDED Requirements

### Requirement: IAM role management cannot delegate unheld permissions
For IAM targets only, `/role.v1.RoleService/CreateRole` with a nonempty mapping set SHALL also require exact `iam.role.permission.update` and the actor's current effective grant for each requested registered permission. `/role.v1.RoleService/ReplaceRolePermissions` SHALL require a current grant for each new or restored mapping in addition to its existing command permission. `/role.v1.RoleService/ChangeRoleStatus` enabling a DISABLED IAM role SHALL require the current grants for its active mappings in addition to its existing command permission. The producer SHALL validate these authorizations under shared ordered locks before entitlement changes; missing required authority SHALL return PERMISSION_DENIED with no successful effects. No role-based exemption SHALL apply. New stale requests and replay SHALL retain existing current command authority, version and persistence ordering. Removal-only replacements, disable and metadata updates SHALL not acquire permissions by side effect.

#### Scenario: Create with registered IAM permissions
- **WHEN** an eligible creator holds the exact create and applicable mapping authority and each selected IAM permission
- **THEN** it can create a non-system IAM role with only those registered permissions and no assignment or application grant.

#### Scenario: Create, replace or enable without current delegation authority
- **WHEN** a new valid command would add or re-enable an IAM permission not currently held by the actor, including on a role held by the actor
- **THEN** the producer denies without role, mapping, version, success audit, outbox or saved successful result changes.

#### Scenario: Permission changes under lock
- **WHEN** a contributing permission change commits before locked delegation evaluation
- **THEN** the command uses current primary permissions and mapping state without trusting Me, JWT role claims or previous checks.
