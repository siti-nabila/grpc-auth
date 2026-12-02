# Login Session Issuance Delta

## ADDED Requirements

### Requirement: Stored producer credentials remain consumable across authentication flows

`/user.v1.UserService/Login` SHALL accept normalized email/password input supported by either existing Register or CreateUser producer, subject to password proof, ACTIVE/nondeleted account, current session issuance rules and safe finite input bounds. `/auth.v1.AuthService/ChangePassword` current_password SHALL accept the corresponding stored producer credential while new_password retains its existing creation policy. This change SHALL NOT silently narrow `/user.v1.UserService/Register` or `/user.v1.UserService/CreateUser` acceptance, normalize password bytes, rewrite stored hashes or weaken authentication. Existing structured validation fields, locale and catalog identities SHALL remain for input outside supported bounds. Register SHALL remain PENDING/token-empty; admin creation SHALL remain restricted with required current iam.user.create authority and idempotency key.

#### Scenario: Administrator creates a plus-address account
- **WHEN** an authorized administrator creates ACTIVE `ana+ops@example.test` with a supported initial password and the owner later supplies that exact credential through an allowed service caller
- **THEN** Login does not reject the email before password proof and successful issuance remains restricted until ChangePassword completes

#### Scenario: Producer accepts a multibyte password
- **WHEN** an ACTIVE account has an existing producer-valid password such as twenty `界` characters or a legacy six-byte password consisting of two `界` characters
- **THEN** Login and ChangePassword current-password proof accept the unchanged bytes, while wrong proof still denies and no credential is exposed through management responses

#### Scenario: Invalid caller inactive target or changed proof is supplied
- **WHEN** service authority is invalid, account eligibility is inactive/deleted, password mismatches or locked account proof changed
- **THEN** existing authentication/permission/dependency/busy outcomes remain and no session or credential response is created by relaxed compatibility validation

### Requirement: Generic credential denials perform equivalent password verification work

For valid credential-shaped input admitted by existing service and identity quotas, unknown and ineligible accounts SHALL perform equivalent supported password-verification work to an eligible account with a wrong password before returning generic LOGIN_FAILED/UNAUTHENTICATED. The work SHALL respect the verified credential-processing capacity and request cancellation. Dependency failures and corrupt stored credentials SHALL NOT be hidden as ordinary password denials. Denial SHALL create no session/refresh credential; independent failed-attempt recording, redaction and rate-rejection behavior SHALL remain unchanged. The service SHALL NOT claim exact network response-time equality.

#### Scenario: Unknown inactive and wrong-password accounts are compared
- **WHEN** valid-shaped admitted attempts target an unknown account, an ineligible account and an eligible account with a wrong password
- **THEN** each performs one equivalent verification operation using supported parameters and returns the same generic denial without an account-specific response or forged user actor

#### Scenario: Cancellation rate rejection or dependency failure occurs
- **WHEN** the attempt is canceled, existing admission rejects it or account lookup fails from a dependency error
- **THEN** no detached dummy work starts and existing CANCELED/DEADLINE_EXCEEDED, structured rate rejection or UNAVAILABLE mapping is preserved respectively

Traceability: GA-01/06, dependent on GA-07 capacity verification; backend owner grpc-auth; AC-33/34 and M-01/06/07/08/10/11 regression. All criteria NOT_STARTED; [design](../../design.md) defines verification and evidence. Access remains EdDSA-only, issuer exact, audience ignored, access15m/session7d/skew30s.
