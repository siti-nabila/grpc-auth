# User List Search Safety Delta

## ADDED Requirements

### Requirement: User keyword input cannot become text-search syntax

`/user.v1.UserService/ListUsers` SHALL treat keyword content as search input rather than raw PostgreSQL text-search operators. Punctuation including parentheses, quotes, ampersands and pipes SHALL NOT create a malformed query expression or be reported as infrastructure unavailability merely because of its spelling. Existing users keyword prefix/full-text and lexeme-substring behavior for supported names, partial/full email including plus/underscore, formatted/digit-only phone SHALL remain compatible. This requirement SHALL NOT import catalog delimiter rules, disable existing documented matching behavior or modify public cursor binding, field numbers, filters, projection or unique totals. Current verified service/iam namespace, ACTIVE nonrestricted session and exact iam.user.read remain mandatory; authority/count/page/collections SHALL share one primary snapshot.

#### Scenario: Punctuation is supplied to combined users search
- **WHEN** an authorized caller searches with `(`, quotes, `&`, `|` or punctuation mixed with normal text
- **THEN** the query safely produces its literal-search result, including empty where appropriate, without a text-query syntax failure, broader authority or partial success

#### Scenario: Existing email name and phone searches are repeated
- **WHEN** a caller repeats baseline full/partial email plus/underscore, name and formatted/digit phone searches together with existing filters and paging
- **THEN** supported matches, unique totals, numeric ID/composite cursor behavior and complete displayed collections remain compatible

#### Scenario: Actual dependency failure or lost permission occurs
- **WHEN** the primary database fails or current iam.user.read is absent
- **THEN** existing UNAVAILABLE or permission denial remains, without treating dependency failure as empty matches, weakening authorization or mutating audit/outbox/version state on success

Traceability: GA-03; backend owner grpc-auth; M-06/09 and user-list-sorting regressions. Status NOT_STARTED; production-query reproduction and dedicated PostgreSQL verification are mandatory per [design](../../design.md), not replaced by mock SQL snapshots.
