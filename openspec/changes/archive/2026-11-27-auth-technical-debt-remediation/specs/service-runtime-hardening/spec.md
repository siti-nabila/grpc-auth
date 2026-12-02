# Service Runtime Hardening

## Purpose

Menjaga koneksi database, penghentian RPC, dan pekerjaan credential tetap aman serta dapat diverifikasi dalam batas single-process MVP tanpa mengubah kontrak bisnis atau menambah infrastructure.

## ADDED Requirements

### Requirement: Database configuration preserves literal values and transport trust

The service SHALL preserve configured database username/password/database-name values literally, including spaces, backslashes and reserved punctuation, while retaining the existing timezone and shared pool behavior. Remote TCP database configuration SHALL require explicit certificate-chain and hostname verification with no plaintext fallback. Plaintext SHALL be permitted only for explicitly local loopback or Unix-socket database connections; omitted local mode SHALL retain legacy development behavior. Invalid or unsafe remote configuration SHALL fail startup without exposing credentials or opening a serving listener. These requirements apply to database access for all 37 registered RPCs and do not authorize deployment or schema changes.

#### Scenario: Credential contains connection-string punctuation
- **WHEN** an operator supplies a synthetic database password containing spaces, backslashes, quotes or URL punctuation
- **THEN** the connector receives the exact password and other configured values, without treating password content as connection options or publishing the connection string

#### Scenario: Remote certificate or hostname cannot be verified
- **WHEN** the configured remote database has an untrusted certificate, a mismatched hostname or unsafe/missing transport mode
- **THEN** startup/configuration or connection establishment fails safely without plaintext fallback, credential disclosure or fabricated successful database verification

#### Scenario: Existing local development configuration is loaded
- **WHEN** the configured database is explicitly loopback or a local Unix socket and transport mode is omitted
- **THEN** local compatibility remains available without granting the same exception to an arbitrary remote hostname

### Requirement: RPC draining is bounded independently of synchronous worker shutdown

Shutdown SHALL stop admitting RPCs and allow existing RPCs a finite drain window before forcing unfinished RPCs to stop. Forced stop SHALL remain usable while graceful drain is running. Request cancellation SHALL retain feature-owned transaction cleanup and uncertain-commit semantics. Owned workers SHALL still be canceled and joined before pool closure; in-progress synchronous log writes SHALL be allowed to finish under the existing runtime-metrics contract. The service SHALL NOT promise bounded total shutdown when an approved synchronous sink is blocked, close its pool before worker join, or leave detached drain/timer goroutines. Repeated and concurrent shutdown calls SHALL remain safe.

#### Scenario: An RPC never completes graceful drain
- **WHEN** a test-controlled RPC remains blocked through the drain window
- **THEN** forced RPC stop proceeds without waiting on the graceful-stop guard, cancellation reaches request work and resource cleanup occurs once after request/worker cleanup

#### Scenario: A synchronous telemetry write is in progress
- **WHEN** RPC drain has finished but an existing telemetry sink is blocked
- **THEN** shutdown waits for that write, starts no replacement sampler, joins the worker after release and only then closes its pool

#### Scenario: Startup failure or repeated stop occurs
- **WHEN** listener creation fails or graceful/forced stop is invoked repeatedly or concurrently
- **THEN** owned clients/workers are released once and no drain timer, worker or connection lease is leaked

### Requirement: Credential processing has a verified process memory envelope

The supported single-process burst and memory budget SHALL be documented and verified for hashing/verification used by Register, Login, CreateUser and ChangePassword. Existing request quotas SHALL NOT be presented as proof of bounded concurrent Argon2 memory. Equivalent denial work SHALL be included in the measurement. If the measured envelope requires concurrency admission, all credential work SHALL share the bound, cancellation SHALL prevent queued work from starting and errors/panics SHALL release capacity. Admission SHALL NOT wait while holding a transaction/lock, alter password hashes or token-bucket quotas, or cause a CreateUser replay to hash again. Capacity rejection for locked CreateUser work SHALL preserve existing user RESOURCE_BUSY/ABORTED with no tentative business commit.

#### Scenario: Supported burst is verified
- **WHEN** synthetic concurrent credential requests are exercised against a recorded process memory budget
- **THEN** evidence records peak memory, latency, concurrency and cancellation outcomes; capacity is either proven safe or explicitly gated, without claiming unmeasured OOM or production readiness

#### Scenario: Capacity is unavailable or request is canceled
- **WHEN** a required bound is exhausted, a queued request is canceled or a credential operation panics
- **THEN** the request does not start detached hashing, hold a transaction while waiting or leak a permit; required mutation/audit/outbox/result atomicity and safe transport outcomes remain

#### Scenario: An identical CreateUser command replays
- **WHEN** an actor with current authority retries an identical committed scoped CreateUser key
- **THEN** the original safe result returns without another password hash, account write, audit, event or version increment

Traceability: GA-02/04/05/07; backend owner grpc-auth; M-07/09/10 regression. All criteria NOT_STARTED; prerequisites, tests and evidence rules are in [design](../../design.md). Actual target transport readiness remains Phase 6 DEP-01.
