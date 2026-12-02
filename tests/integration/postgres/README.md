# PostgreSQL foundation verification

Suite ini opt-in dengan build tag `postgres`; default `go test ./...` tidak
memilih package atau membuka database suite. Semua source/helper khusus suite
memiliki tag yang sama. Runner memakai testutils.Run dan scenario .go biasa.

## Prerequisites

User/CI menyediakan **database test khusus** terpisah dari database aplikasi.
Database aplikasi project bernama `user` secara eksplisit ditolak, bersama
system databases postgres/template0/template1. Suite tidak membuat database,
menjalankan Docker atau mengambil koneksi dari env.yaml. Jangan menggunakan
kredensial produksi atau menulis DSN/password dalam repository/report/chat.

Isi environment proses test secara privat:

- `GRPC_AUTH_POSTGRES_TEST_ENABLED=1` (nilai lain ditolak).
- `GRPC_AUTH_POSTGRES_TEST_DSN`: PostgreSQL DSN database test khusus.
- `GRPC_AUTH_POSTGRES_TEST_DATABASE`: nama database test yang harus sama persis
  dengan current_database(). Nama ini tidak boleh database aplikasi.

## Commands

Guard-only verification tanpa environment/network/database:

```sh
rtk proxy go test -tags=postgres ./tests/integration/postgres -run '^TestPostgresConfiguration$'
```

Readiness pada database test yang telah disediakan dan dipilih eksplisit:

```sh
rtk proxy go test -tags=postgres ./tests/integration/postgres
```

Jika configuration tidak lengkap, tidak cocok atau database tidak terjangkau,
requested readiness test **FAIL**, bukan SKIP/PASS; verification gate BLOCKED.
DSN wajib menyebut nama database test yang sama secara eksplisit (keyword atau URI); dbname hilang, berbeda atau override duplicate ke database aplikasi ditolak sebelum koneksi.
Koneksi memeriksa identity melalui transaksi READ ONLY sebelum pool diberikan
ke consumer, dan pool ditutup pada failure/cleanup. Pesan tidak memuat DSN,
credential atau detail server. Dua pool slots disediakan. Harness memverifikasi pg_backend_pid berbeda pada
koneksi A/B, scope sama busy dan scope berbeda tetap berjalan, serta acquisition
setelah commit dan acknowledged cancellation/rollback melalui channel/barrier.
Tidak ada sleep yang dipakai sebagai proof.

## Current coverage and remaining gates

Suite saat ini mencakup guard/readiness, schema fixture disposable, synthetic
user/profile/member assignment, defaults/constraints yang dicocokkan ke metadata
read-only, replacement connection, namespace collision/setup cancellation,
cleanup pool/schema dan interleaving dua physical connections. Seed hash berupa
marker yang tidak dapat dipakai login; tidak menyalin akun atau credential aplikasi.

Setiap schema memakai prefix grpc_auth_test_ dan nama unik process/counter.
CREATE dan fixture DDL berada dalam satu transaksi; schema existing tidak diadopsi
atau dihapus saat setup gagal. search_path dikirim sebagai startup option DSN
untuk setiap physical/replacement connection; public tidak menjadi fallback.
Cleanup memakai ownership privat, memverifikasi kembali database test dan hanya
menghapus namespace fixture miliknya. Database test disediakan terpisah di luar
suite; suite tidak membuat/drop database atau menjalankan migration/seed produksi.

Pengujian race pada test database yang dipilih eksplisit:

```sh
rtk proxy go test -race -tags=postgres ./tests/integration/postgres
```

Production lifecycle scenarios memakai BeginTx(requestCtx), owner feature,
bound repositories serta ORM v1.7.0 untuk commit/rollback/operation failure/panic/
automatic cancellation, lock release dan pool reuse. Register membuktikan
canonical-email contention, sequential partial-failure rollback dan response
setelah commit; profile membuktikan same-user exclusion, independent users,
owner/response identity dan full replacement.

Persistence consumer fixture menguji mutation/audit/outbox/safe-result atomicity,
actual FK/PK failure rollback, pending event, conflict/replay sebelum stale version,
current permission sebelum replay, different target, concurrent claims, lost
response, fixed 24-hour expiry replacement serta NO_OP tanpa event/audit kedua.
Security fixture commit status/auth_version + required audit/event lalu denial;
failure sebelum commit rollback semuanya. Tidak ada broker, refresh RPC atau general idempotency pada Register/self-profile.

F-01..F-12 hanya criterion fondasi scoped pada
[evidence ledger](../../../openspec/changes/archive/2026-10-10-auth-transaction-foundation/evidence.md).
Real RefreshSession, last-admin dan production privileged command wiring belum
dibuktikan. Fixture tidak menandai seluruh source AC atau MVP PASS.

Evidence menyertakan commit/module/PostgreSQL version, waktu, command tanpa
secret dan expected/actual result. Database test belum tersedia membuat required
PostgreSQL execution gates BLOCKED; mock/config tests tidak menggantikannya.

## Baseline IAM sintetis (MVP 0)

Pada database test khusus dengan tiga environment variable di atas:

```sh
rtk proxy go test -tags=postgres ./tests/integration/postgres -run '^TestPostgresIAMBaseline$' -count=1 -v
```

Test memakai schema disposable milik harness. Identitas database diperiksa
sebelum membuat schema; `search_path` hanya schema fixture dan `pg_catalog`.
DDL berasal dari `fixtures/schema.sql` yang dicocokkan dengan metadata baseline,
bukan migration backfill legacy yang mengasumsikan tabel lama di `public`.
Seed menggunakan `docs/sql/user-management/02_seed_catalog.sql` dengan
pengalihan schema di salinan dalam memori. Synthetic roles dan akun hanya
ditambahkan di schema fixture. Test memverifikasi katalog, flag sistem, Member, recovery admin,
role numeric, assignment, dan audit/outbox seed, termasuk seed ulang tanpa efek.
Cleanup hanya menghapus schema fixture; tidak ada data akun aplikasi yang disalin.

Untuk uji REST berpasangan, tambahkan `GRPC_AUTH_TEST_REST_ORC_DIR` dengan
path absolut checkout `rest-orc` dan jalankan `TestPostgresIAMREST`. Producer
terdaftar memakai TLS pada port loopback ephemeral; proses REST hanya menerima
alamat, CA tes, dan token layanan sintetis. DSN tetap di proses producer.
Jalankan satu suite PostgreSQL per database test pada satu waktu: schema
mengisolasi tabel, bukan advisory lock PostgreSQL.

Untuk mode browser pada `TestPostgresIAMREST`, isi empat path absolut:
`MVP0_IAM_BROWSER_CHROMIUM` (Chromium terpasang),
`MVP0_IAM_BROWSER_PLAYWRIGHT` (`playwright/index.js`),
`MVP0_IAM_BROWSER_CERT_FILE` (sertifikat loopback `localhost` yang sudah dipercaya),
dan `MVP0_IAM_BROWSER_KEY_FILE` (file privat tanpa akses group/other). Jika semua
kosong, test hanya menjalankan REST lewat HTTP. Sertifikat yang tidak dipercaya
adalah blocker; jangan gunakan bypass atau ubah trust sistem.

`TestPostgresIAMAuditHistory` mencakup halaman tanpa filter berisi audit seed
baru, fixture histori IAM lama, dan audit runtime. Snapshot yang tidak cocok
dengan format aman tetap ditolak tanpa hasil parsial.

## Login session producer

`TestPostgresLoginProducer` menjalankan production Login assembly dengan actual
Argon2 verifier, issuer, repositories dan foundation Me/ListUsers consumers.
Fixture menambahkan session/refresh dan dependency authorization read hanya dalam
schema miliknya; tidak menjalankan migration aplikasi. User/password/hash fixture
bersifat sintetis dan tidak membaca akun aplikasi.

Coverage: atomic session + digest-only refresh + SESSION_CREATED audit, seven-day
expiry/initial NULL state/FK/uniqueness, unchanged user versions/no outbox/replay,
response-loss Login baru, restricted Me/ListUsers, actual write-trigger/sign/deferred
commit failures, stale password/status proof, busy/cancellation/panic/rollback,
lock release dan pool reuse. Race memakai channel barriers dan dua backend PID
berbeda; password/status command masih controlled fixture mutation under the
canonical user lock, bukan klaim production lifecycle RPC telah tersedia.

```sh
rtk proxy go test -tags=postgres ./tests/integration/postgres -run '^TestPostgresLoginProducer$' -count=1 -v
rtk proxy go test -race -tags=postgres ./tests/integration/postgres -count=1 -v
```

`env-test.yaml` lokal dapat dipakai untuk menyiapkan ketiga environment variable
secara privat dari `Database.GRPC_AUTH_TEST`. File tersebut di-ignore dan tidak
dibaca otomatis oleh suite atau runtime. Guard opt-in/explicit DSN/expected database
tetap wajib; tidak ada fallback `env.yaml`. Simpan hanya safe database identity,
PostgreSQL version, backend IDs dan hasil di [producer evidence](../../../openspec/changes/archive/2026-10-10-auth-login-session-producer/evidence.md).

## Session foundation consumers

`TestPostgresSessionFoundation`, `TestPostgresSessionProfileConcurrency` dan
`TestPostgresSecurityAttempts` menjalankan production consumer dengan credential
dari real Login. Channel barriers dengan dua backend membuktikan RR/read-only
snapshot, post-commit role/app/permission visibility, locked stale-actor denial,
contention/retention, cancellation/panic/cleanup dan pool reuse. Required mutation,
audit, outbox serta deferred commit failures membuktikan atomicity; Profile
version/no-op/auth_version/session dan Register PENDING/no-credential counts
diperiksa. Failed-attempt transaction dimulai setelah mutation rollback.

Suite tetap memakai explicit opt-in/tag/DSN/dedicated database guard di atas,
tanpa Docker, application migration/seed atau baseline database writes. Minimal
owned search fixture tidak menginstal extension maupun production search
trigger/index. Readiness external dan actual server cutover belum diklaim PASS.
