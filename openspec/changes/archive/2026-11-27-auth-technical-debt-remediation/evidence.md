# Implementation evidence

27 November 2026 (Asia/Jakarta). Verified against working tree based on `dbbd1e3` using Go 1.26.2 darwin/arm64 and dedicated PostgreSQL 16.13. Existing unrelated changes to module/build files and catalog OpenSpec remain in the working tree. The application database and deployed credentials were outside the verification environment.

| Finding | Result | Evidence |
| --- | --- | --- |
| GA-01 | PASS | The baseline Login scenario failed before account lookup for producer-valid input. Unit and registered PostgreSQL tests pass for CreateUser with a plus-address and multibyte password, restricted Login, ChangePassword using the original bytes, and fresh unrestricted Login. Existing ASCII, legacy multibyte, denial, eligibility, replay and transaction scenarios pass. |
| GA-02 | PASS | The production PostgreSQL pool connected via SCRAM using a synthetic username, password and database name containing spaces and punctuation. The connection returned the exact username/database and Asia/Jakarta timezone. Config tests cover IPv4, IPv6, Unix socket and redacted errors. |
| GA-03 | PASS | On the disposable PostgreSQL fixture, the baseline users search returned a PostgreSQL text-query syntax error for ordinary punctuation. The fixed production query passed punctuation and existing email, name, formatted/digit-only phone, filter, count and cursor regressions in normal and race runs. |
| GA-04 | PASS (backend fixture) | PostgreSQL TLS fixture with an IP SAN and a local synthetic CA. Production pool passed verified TLS and `pg_stat_ssl` reported TLS for the connection. Wrong CA and hostname produced their respective X.509 verification errors. Config tests reject unsafe remote modes and ambient host address overrides. Actual target verification remains Phase 6 DEP-01. |
| GA-05 | PASS | An in-memory TLS gRPC handler blocked until request cancellation. Both the five-second fallback and concurrent explicit Stop reached the handler and joined it. Existing listener failure, repeated stop, blocked synchronous telemetry writer, and PostgreSQL cancellation/connection reuse scenarios passed. |
| GA-06 | PASS | Denial scenarios exercise the real Argon2 verifier on a fixed synthetic hash for unknown and ineligible accounts. Existing wrong-password path, cancellation, dependency and independent denial audit tests passed. The measurements below characterize local hashing work. Network response-time equivalence was outside the measurement. |
| GA-07 | PASS (local envelope) | Two shared slots cover the real Login, Register, ChangePassword and CreateUser wiring. Deterministic tests cover canceled waiting, nonblocking busy acquisition, panic release and reuse. PostgreSQL registered user management confirms keyed replay and rollback outcomes. See the measured local envelope below. |
| GA-08 | PASS | Logger scenario checks different JSON/text output, omitted/stdout alias, redacted invalid mode, legacy InitLog compatibility and telemetry safety. |
| GA-09 | PASS | README, OpenSpec context and local AGENTS match active startup/authentication, transaction ownership, supported toolchain and cursor behavior. AGENTS.md is ignored by this checkout and was updated locally. |
| GA-10 | PASS (internal cleanup and exported API disposition) | Whole-tree symbol scan found no callers for the deleted internal pagination helpers. Local sibling search found no DBLogger consumers but cannot establish external compatibility. DBLogger and interpolation files are retained. |
| GA-11 | PASS | Repository search found no collector configuration. On 27 November the user confirmed that the collector has yet to be built and may use Kibana, HyperDX, or a similar stack. Each logger now writes to one active file through Lumberjack. Tests cover a single file stream, directory initialization failure, redacted write failures, rotation at 20 MiB, compression, maximum backup count and age, and synchronous shutdown. The daily rotation module and its unused dependencies were removed. README records the future collector inputs and rotation checks. |

## Local credential envelope

A two-second synthetic workload on an Apple arm64 host with 10 logical CPUs and 16 GiB RAM used the production Argon2id parameters (64 MiB, one iteration, four lanes). It modeled one operation for Register, CreateUser and Login (including dummy verification), with consecutive verification and hash operations for ChangePassword. Measurements are per run from getrusage, not deployable process limits. The assumed fixture budget for the credential workload was 768 MiB peak RSS.

| Concurrent workers | Peak RSS (MiB) | Requests in run | Max observed work time (ms) |
| --- | ---: | ---: | ---: |
| 1 | 199 | 218 | 16.2 |
| 2 | 456 | 264 | 23.6 |
| 4 | 777 | 277 | 68.2 |
| 8 | 1,163 | 288 | 183.1 |

Two slots fit that local budget. Separate normal and race tests cover cancellation/permit cleanup and production flow wiring. In-flight Argon2 work finishes synchronously, so cancellation prevents pending work from starting. Measure again against the target process memory budget before raising the ceiling.

## Verification commands

- `go test ./...`, `go test -race ./...`, `go vet ./...` and `make build` with an isolated build destination.
- `GOWORK=off GOPROXY=off GOSUMDB=off go test -mod=readonly ./...` against cached published pins.
- `go test -tags=postgres ./tests/integration/postgres` and `go test -race -tags=postgres ./tests/integration/postgres` on a disposable test database with pg_trgm, plus final targeted normal/race runs for UserManagement, CatalogKeywordUsers, UserListLifecycle, CommitAcknowledgement, RefreshLifecycle and TransactionOwnership.
- `openspec validate auth-technical-debt-remediation --strict --no-interactive`, local link and YAML checks, and `git diff --check`.

All applicable AC/M checks remain regression references. Actual release, target TLS, and consuming-client verification retain Phase 6 DEP-01 ownership. Collector setup and rotation verification belong to the future observability integration.
