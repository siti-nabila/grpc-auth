# Logger Configuration and Rotation Delta

## ADDED Requirements

### Requirement: HTTP and database logger modes are honored independently

The service SHALL honor configured HTTPMode and DBMode independently for their corresponding loggers. Explicit text/json formats SHALL select those formatters; missing mode and legacy stdout SHALL retain text output without changing the stdout sink. Unsupported modes SHALL fail configuration safely rather than silently selecting a format. Existing fixed telemetry schema, redaction, synchronous write behavior and exported logger-call compatibility SHALL remain; no additional secret-derived labels or raw database arguments SHALL be logged.

#### Scenario: Different logger formats are configured
- **WHEN** HTTPMode=json and DBMode=text are configured
- **THEN** HTTP output is valid JSON and database output is text without forcing either logger to use the other's formatter or changing the runtime summary payload

#### Scenario: Legacy default or unsupported value is supplied
- **WHEN** mode is omitted, equals legacy stdout or contains an unsupported value
- **THEN** the first two preserve text/stdout behavior and the unsupported value fails safely without publishing configuration secrets

### Requirement: File logging has one verified rotation owner

File logging SHALL produce one retained file copy of each entry per corresponding logger, alongside the existing stdout destination. Active file paths and rotation size, retention and compression SHALL be documented and verified. Before removing a writer or dependency, compatibility with any existing collector SHALL be verified. If an existing collector's compatibility is unknown, the required file stream SHALL remain pending resolution. When no collector is configured, backend file rotation MAY be verified independently and the future integration SHALL verify its selected ingestion source and behavior across rotation and restart. Write/initialization failures SHALL remain observable safely and acquired writer resources SHALL be finalized without abandoning in-progress synchronous writes.

#### Scenario: A logger emits and rotates an entry
- **WHEN** a synthetic entry is written and configured rotation/retention/compression conditions are exercised
- **THEN** one file stream retains the entry at the documented active path with the documented policy, without a second independently rotated copy

#### Scenario: No collector is configured
- **WHEN** operators confirm that no collector exists and verify local file rotation
- **THEN** each logger uses one file stream and the collector follow-up records the JSON source options and checks for rotation and restart

#### Scenario: Writer initialization or output fails
- **WHEN** partial writer initialization fails, the writer rejects output or shutdown occurs during synchronous output
- **THEN** acquired resources are cleaned up, failure remains safely observable and worker/sink completion follows the existing join contract without detached background replacement

Traceability: GA-08/11; backend owner grpc-auth, collector compatibility owned by environment operator; M-11 regression. Status NOT_STARTED; verification and dispositions are recorded under [design](../../design.md). No change to metrics schema, admission quotas or Phase 6 DEP-01 status.
