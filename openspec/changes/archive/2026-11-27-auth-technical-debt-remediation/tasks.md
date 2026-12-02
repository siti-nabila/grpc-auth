# Tasks

Semua checkbox adalah pekerjaan fase apply, belum dikerjakan saat proposal. Jalankan shell melalui RTK; test baru tetap di tests/ dengan runner/scenario/mocks/fixtures existing. Catat actual result/disposition GA-01..11 pada evidence.md saat apply, bukan mengubah source-inspection menjadi PASS. External deployment/collector/CA/package-consumer receipts tidak diwakili fixture; actual deployment tetap Phase 6 DEP-01 di spec utama.

## 1. Compatibility credential dan regression lintas flow — GA-01

- [x] 1.1 Tambahkan regression yang gagal pada baseline untuk CreateUser -> Login -> ChangePassword: plus-email, password20 karakter multibyte, legacy6-byte multibyte, ASCII boundaries dan wrong password; verifikasi test benar-benar mencapai production validation/proof, bukan mock yang melewati validator.
- [x] 1.2 Terapkan compatibility consumer dan reuse predicate minimal sesuai design tanpa mempersempit acceptance producer atau mengubah NewPassword policy; verifikasi tests domain/handler/auth/user PASS, structured field errors/locale tetap, bytes password tidak dinormalisasi dan input tetap bounded.
- [x] 1.3 Verifikasi service/IAM/permission/restricted checks, pending activation, stale locked proof, CreateUser keyed replay tanpa hashing dan rollback pada failure; jalankan targeted feature/registered-pipeline tests dan dokumentasikan acceptance credential pada docs/user-management-api.md serta docs/session-lifecycle.md dengan local-link check.

## 2. Database literal connection values — GA-02

- [x] 2.1 Ganti raw DSN concatenation memakai stdlib URL encoding di pool factory existing; verifikasi round-trip password spasi/backslash/quote/reserved punctuation serta username/database-name, IPv4/IPv6/Unix socket dan timezone tanpa network atau secret actual.
- [x] 2.2 Tambahkan error-redaction/config regression di tests/ sesuai layer dan perbarui contoh connection setup aman; targeted tests PASS serta exception/error/log tidak berisi synthetic credential sentinel. Parser PASS tidak dicatat sebagai live-connect PASS.

## 3. Literal users-search dengan bukti PostgreSQL — GA-03

- [x] 3.1 Reproduksi input `(`, quote, ampersand dan pipe lewat production ListUsers query pada dedicated opt-in PostgreSQL fixture; verifikasi actual error/query behavior sebelum patch dan catat BLOCKED bila DB khusus tidak tersedia, tanpa memakai application DB atau Docker.
- [x] 3.2 Berdasarkan reproduksi, bangun prefix expression dari lexeme literal melalui builder/parameter binding existing tanpa migration/dependency/sibling edit; verifikasi punctuation tidak menyebabkan syntax failure dan dependency failure tetap UNAVAILABLE. Jika reproduksi membantah finding, tulis evidence/disposition dan hindari semantic patch yang tidak diperlukan.
- [x] 3.3 Jalankan users baseline regression full/partial plus/underscore email, name, formatted/digit phone, filters/sort/projection/unique totals dan numeric/composite cursor; update docs/session-lifecycle.md hanya untuk behavior yang dibuktikan, dan verifikasi normal/race targeted PostgreSQL tests serta local links.

## 4. Database transport configuration — GA-04

- [x] 4.1 Tambahkan SSLMode/SSLRootCert pada config database dan validator/wiring/example: explicit remote verify-full, local loopback/Unix compatibility, unsafe remote rejection sebelum resource startup; verifikasi config/parser tests mencakup localhost/IP IPv4/IPv6, remote hostname, missing mode, unsupported mode dan safe errors.
- [x] 4.2 Tambahkan controlled TLS PostgreSQL connector verification: trusted CA/hostname berhasil, wrong CA/hostname gagal tanpa plaintext fallback; jalankan hanya fixture/test environment khusus. Catat BLOCKED bila environment belum ada, jangan menandai actual target DEP-01 PASS.
- [x] 4.3 Dokumentasikan perubahan konfigurasi remote, CA source, local exception dan rollback aman pada README/env.example/docs readiness; verifikasi contoh tidak memuat secret, mode konsisten dengan code, YAML shape valid dan tidak mengedit env.yaml actual. Actual environment verification tetap prerequisite release pada DEP-01, bukan task deploy di change ini.

## 5. Bounded RPC drain dengan worker join existing — GA-05

- [x] 5.1 Pisahkan RPC drain fallback dari once-only resource cleanup memakai internal named duration sesuai design; verifikasi blocked handler menerima cancellation, underlying forced stop tidak tertahan graceful guard dan drain/timer goroutines selesai.
- [x] 5.2 Tambahkan deterministic channel/barrier tests untuk concurrent/repeated stop, listener failure, canceled transaction cleanup dan client/pool reuse; jalankan targeted normal/race tests, tanpa sleep sebagai satu-satunya proof dan tanpa klaim guaranteed rollback pada uncertain commit.
- [x] 5.3 Pertahankan blocked synchronous telemetry-write test: drain RPC selesai tetapi pool belum ditutup sampai sink dilepas dan worker join; verifikasi lifecycle tests PASS dan dokumentasikan bahwa drain bound bukan bound total shutdown.

## 6. Capacity credential processing lalu generic denial work — GA-07, GA-06

- [x] 6.1 Ukur synthetic burst Register/Login/CreateUser/ChangePassword termasuk calon dummy-verification work dengan hardware/memory budget eksplisit; verifikasi evidence mencatat peak RSS, concurrency, latency dan cancellation, membedakan theoretical envelope dari actual measurement.
- [x] 6.2 Jika budget membutuhkan guard, implementasikan satu shared bounded permit gate minimal tanpa worker pool/config/framework baru: context-aware pretransaction wait, nonblocking RESOURCE_BUSY untuk locked CreateUser dan release pada error/panic; jika aman tanpa guard, catat supported ceiling/upgrade trigger dan measured disposition. Verifikasi all4 flows/race, permit leak, no waiting under tx dan replay tanpa hashing.
- [x] 6.3 Setelah capacity evidence aman, lakukan satu equivalent supported password verification untuk valid-shaped unknown/ineligible dan eligible wrong-password attempt menggunakan precomputed dummy hash; verifikasi verifier call count/parameter, generic denial/failed-audit order, actual dependency/corrupt-hash distinction, rate rejection dan cancellation tanpa detached work.
- [x] 6.4 Dokumentasikan measured local capacity/denial-work limit dan jalankan controlled timing benchmark sebagai evidence, bukan flaky equality assertion; verifikasi quota/burst/cap/TTL existing, hash format, credential redaction serta Login/ChangePassword transaction failure regressions tetap PASS. Gap environment dicatat BLOCKED, bukan production capacity claim.

## 7. Logger format dan single rotation stream — GA-08, GA-11

- [x] 7.1 Hubungkan HTTPMode/DBMode ke formatter terpisah dengan missing/stdout legacy text alias dan explicit text/json; verifikasi config/logger tests untuk kombinasi, unsupported mode, exported InitLog compatibility serta telemetry/redaction tanpa mengubah stdout sink.
- [x] 7.2 Catat nama file, kebijakan rotasi, dan status collector sebelum memilih satu writer. Jika collector yang ada belum terverifikasi, pertahankan file stream yang diperlukan. Pengguna mengonfirmasi collector belum dibuat. Verifikasi ingest dan rotasi dijadwalkan saat integrasi collector.
- [x] 7.3 Gunakan satu writer Lumberjack per logger dan hapus dependency rotasi harian yang sudah tidak digunakan. Uji satu file per logger, stdout, ukuran, usia, jumlah dan kompresi backup, kegagalan writer/inisialisasi, dan shutdown sinkron dengan normal/race test.
- [x] 7.4 Dokumentasikan format, nama file, retensi, dan panduan integrasi collector yang belum dibuat di README dan env.example.yaml. Verifikasi YAML serta rujukan dokumentasi.

## 8. Dokumentasi current dan proven dead code — GA-09, GA-10

- [x] 8.1 Selaraskan current AGENTS/README/openspec config context dengan37 methods, actual interceptor order, EdDSA15m/session7d, PENDING/token-empty, feature-owned sequential transactions serta Go/PostgreSQL prerequisites; verifikasi against source/spec inventory, YAML/local links dan label historical yang tetap dipertahankan.
- [x] 8.2 Ulangi whole-tree symbol/dynamic-reference scan untuk tiga obsolete pagination helpers; hapus hanya yang tetap tanpa caller beserta unused import, lalu verifikasi compile/targeted sorting/cursor tests dan public ListUsers compatibility tanpa memindahkan legacy tests.
- [x] 8.3 Catat external-use verification untuk exported DBLogger dan interpolation-only files; hapus236 baris hanya bila kompatibilitas terbukti dan scope tetap aman. Jika external evidence tidak tersedia, retain API dan catat disposition secara eksplisit; verifikasi tree references, default/standalone compilation dan README sesuai keputusan. Jangan menghapus retained JWT API atau driver yang masih dipakai.

## 9. Integration verification dan handoff

- [x] 9.1 Jalankan gofmt pada Go yang berubah, relevant targeted tests lalu default go test ./..., go vet ./..., race detector dan make build untuk wiring; ulangi GOWORK=off dengan published pins. Verifikasi semua command/versions/working-tree identity dicatat; tanpa dependency update atau sibling changes sebagai side effect.
- [x] 9.2 Jalankan opt-in dedicated PostgreSQL regression normal/race untuk search, cancellation/lease cleanup, dua physical connections/barriers, last-admin, idempotency serta refresh reuse commit-on-denial yang terdampak; verifikasi no default-suite DB access, application data tetap untouched dan unavailable prerequisite dilaporkan BLOCKED.
- [x] 9.3 Rekonsiliasi acceptance ledger GA-01..11 dengan actual result, retained/pending compatibility dispositions dan AC/M regression; verifikasi37 descriptors/locale/error details, no-op/replay/version, required evidence atomicity serta secret redaction. Jangan menutup deployment Phase6 DEP-01 dari backend receipts.
- [x] 9.4 Jalankan openspec validate auth-technical-debt-remediation --strict --no-interactive, local-link/YAML checks dan git diff --check/status; verifikasi hanya authorized files berubah, hunks user dipertahankan, semua checklist yang selesai memiliki evidence dan handoff menyebut gate yang belum diverifikasi. Jangan commit/deploy/archive tanpa permintaan terpisah.
