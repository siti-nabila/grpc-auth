# Design

## Context

Motivasi dan scope ada pada [proposal](proposal.md). Audit memakai HEAD `dbbd1e3` beserta working tree user, bukan clean release. Graph `2462cb0...` hanya routing; source diverifikasi langsung. Baseline audit melaporkan workspace race tests, standalone module tests, dan vet PASS; PostgreSQL, network timing, capacity, deployed TLS/collector serta external package consumers belum diverifikasi. Baseline ini bukan evidence implementasi change.

Flow actual: `cmd/main.go` -> configs -> TLS/service/admission/attempt/session/rate -> handler -> feature -> bound repository -> primary PostgreSQL. Feature tetap owner `Begin/Commit/Rollback/TryLock`; technical adapter memakai shared pool dan ORM PostgreSQL transaction lock. Credential producer melakukan Argon2, kemudian mutasi/audit/outbox/result sesuai command existing. ListUsers menjalankan authority/count/page/collections dalam snapshot yang sama.

## Goals / Non-Goals

**Goals:** defect lintas flow ditutup sekali di tempat yang tepat; risk dibuktikan sebelum solusi diperbesar; seluruh GA-01..11 memiliki disposition dan verification yang jelas.

**Non-Goals:** mengganti layers, menambah interface/factory/framework, mengubah algoritma atau hash format, membuat retry commit, mengubah angka token bucket, atau menghapus public Go API berdasarkan pencarian lokal saja. Dokumentasi historis tidak diubah menjadi seolah-olah evidence current.

## Decisions

### 1. Compatibility credential, bukan satu validator untuk semua tujuan

GA-01 berasal dari `domain/user_management.go:64–73`, `domain/auth.go:63–65,121–137`, serta `domain/password.go`. CreateUser memakai mail parser/Unicode character count; Register/Login memakai regex/byte count. Contoh minimal: `ana+ops@example.test` dan password dua puluh `界` lolos creation tetapi ditolak Login. Password legacy dua `界` juga memenuhi enam byte meskipun hanya dua karakter.

Pertahankan acceptance producer existing. Login menerima normalized email dan password yang valid menurut salah satu producer existing, kemudian selalu memerlukan lookup, password proof, ACTIVE/nondeleted state dan locked recheck. CurrentPassword menerima credential tersimpan yang didukung producer; NewPassword mempertahankan policy creation-password yang sudah berlaku pada ChangePassword. Extract hanya predicate yang benar-benar sama di domain; pertahankan structured field error/locale dan batas input maksimum yang diturunkan dari gabungan batas producer (bukan input tak terbatas). Tidak menyimpan format/policy baru pada DB dan tidak mengubah hash existing.

Alternatif menambah regex plus saja meninggalkan Unicode-password defect. Memaksa producer mengikuti validator Login mempersempit API CreateUser dan tidak memperbaiki akun yang sudah tersimpan. Generic configurable validation engine tidak diperlukan.

Scope RPC: Register/Login/CreateUser/ChangePassword. Register tetap service-only PENDING/token-empty; CreateUser tetap current `iam.user.create` + required key; Login service-only; ChangePassword berasal dari principal sendiri termasuk restricted account. Jangan mempercayai payload actor.

### 2. Escaping dan TLS pada konfigurasi pool existing

GA-02/04 ada di `pkg/database/postgres.go:66–85`. Gunakan `net/url` untuk connection URL/encoded query values, bukan concatenation/escaping manual atau dependency baru. Pertahankan timezone Asia/Jakarta, primary pool reuse, port/IPv6 behavior, dan error yang tidak mengekspos DSN. Connector parse test tidak sama dengan successful connection.

Usulkan dua field additive pada DBConfig/env.example: `SSLMode` dan `SSLRootCert`. Remote TCP host wajib explicit `verify-full`; CA memakai root cert yang dipilih operator atau trust store yang didukung driver. Tidak ada fallback `require`/`prefer`/`allow` atau verification bypass. `disable` hanya untuk explicit loopback atau Unix socket lokal; missing SSLMode pada host lokal mempertahankan development compatibility. Missing/unsafe remote mode ditolak dengan pesan aman sebelum startup membuka pool/listener. Jangan membaca atau mengedit secret pada env.yaml aktual saat implementasi.

Ini perubahan konfigurasi remote yang disengaja untuk hardening, bukan klaim deployment sudah aman. Contoh config dan operator migration wajib menyertai code. Actual target CA/hostname/rotation tetap DEP-01 milik environment owner. Tidak mengubah outbound gRPC client atau menambah schema DB.

### 3. Reproduksi parser users-search sebelum mengganti ekspresi

GA-03 ada di `reader/user_list_query.go:47–58`: `(` menjadi `(:*` sebelum `to_tsquery`. Parameter binding mencegah SQL injection, tetapi tidak meng-escape text-search language. Reproduksi di fixture PostgreSQL khusus memakai production query dahulu. Jika dugaan failure tidak terbukti, catat disposition dengan actual result; jangan mengubah matching tanpa alasan.

Fix terkecil menghasilkan prefix query dari lexeme literal yang sudah diparse PostgreSQL, menjaga prefix-AND OR existing lexeme-text substring. Gunakan builder ORM/parameter binding existing. Jangan menerapkan separator catalog ke users atau mengubah full/partial email plus/underscore, name, formatted/digit phone, filters, unique total dan cursor binding. SQL query fragment pada reader tetap statis dengan bound request arguments. Tidak perlu helper DB/migration baru; jika dukungan ORM/DB tidak cukup, laporkan gap dan BLOCKED, bukan bypass ORM atau mengganti sibling.

### 4. Batasi drain RPC, pertahankan worker join sinkron

GA-05 ada di `configs/server.go:161–172`. Gunakan satu named internal drain duration (rekomendasi awal 5 detik) yang terpisah dari handshake `ConnectionTimeout`. Timer fallback memanggil underlying `grpc.Server.Stop`, bukan wrapper yang terblokir oleh `sync.Once`. Sesudah drain/fallback, cancel/join worker, tutup outbound client, lalu pool; resource cleanup tetap once-only dan tidak meninggalkan goroutine drain/timer.

Requirement existing `local-runtime-metrics / Sample freshness and worker lifetime remain explicit` mengizinkan menunggu synchronous log write. Karena itu tidak ada janji total shutdown selesai lima detik, detached log goroutine, atau pemutusan writer paksa. Test blocked RPC dan blocked log sink harus terpisah. Tidak menambah knob deployment untuk nilai yang belum perlu berubah per environment.

### 5. Capacity proof sebelum menambah semaphore; denial work sesudahnya

GA-06: `login_session.go:122–137` melewati verifier pada unknown/ineligible account. GA-07: `password.go:23–38` memakai 64 MiB/operasi; ingress burst100 tidak membatasi concurrent hashing lintas IP. Angka 6.25 GiB adalah envelope teoritis 100 operasi, bukan peak RSS yang sudah diukur atau bukti OOM.

Ukur Register/Login/ChangePassword/CreateUser pada controlled local budget: peak RSS, concurrency, latency dan canceled requests. Catat hardware, memory budget, flags, parameter hash dan input sintetis. Jika batas aman existing terbukti, simpan limit yang diketahui dan upgrade trigger; jangan menambah abstraction. Jika tidak, pilih satu bounded process-wide permit gate dengan kapasitas immutable dari hasil pengukuran; tidak menambah worker pool, Redis atau dependency.

Gate digunakan semua hash/verify producer termasuk dummy denial. Wait hanya sebelum transaction/lock dan menghormati request context; untuk CreateUser yang hash-nya setelah replay di transaction, jangan menunggu permit sambil memegang lock. Gunakan nonblocking acquisition dan existing `user.RESOURCE_BUSY`/ABORTED jika permit tidak tersedia, lalu rollback; replay tetap tidak melakukan hashing. Entry point lain mempertahankan cancellation/deadline dan tidak membuat detached credential work. Permit release wajib pada error/panic. Angka quota dan RetryInfo limiter tidak berubah; permit bukan token bucket kedua.

Sesudah envelope aman, gunakan satu valid precomputed dummy hash dengan parameter existing untuk unknown/ineligible account yang inputnya valid. Dependency failure tidak disamakan dengan credential denial; corrupt hash tetap dependency failure. Generic LOGIN_FAILED, failed-audit order dan caller authentication tetap. Unit test membuktikan work count/parameter; benchmark timing tidak menjadi flaky pass/fail equality assertion.

### 6. Logger settings dan satu file rotation owner

GA-08 ada di `configs/config.go:61–64`: konfigurasi dibaca tetapi startup hard-code text. Peta `HTTPMode`/`DBMode` ke formatter logger masing-masing. Missing/`stdout` mempertahankan text sebagai legacy alias; `text`/`json` adalah explicit formatter, nilai lain ditolak dengan pesan aman. Sink stdout existing tetap ada. Pertahankan exported `InitLog` behavior untuk caller existing; tambah hanya entry wiring yang perlu, tanpa framework logger.

GA-11: pengguna mengonfirmasi pada 27 November 2026 bahwa collector belum dibuat. Gunakan satu writer Lumberjack existing per logger untuk `logs/http.log` dan `logs/db.log`, dengan rotasi 20 MiB, kompresi, dan batas 10 backup berusia maksimal 30 hari saat housekeeping. Tutup file setelah worker join. README mencatat pilihan sumber JSON dan verifikasi rotasi untuk integrasi Kibana, HyperDX, atau alat sejenis nanti.

### 7. Penghapusan yang terbukti dan dokumentasi current

GA-10: hapus tiga helper obsolete pada `domain/user.go:72–124` setelah ulangi whole-tree symbol scan termasuk test/dynamic reference. `db.wrapper.go` dan `helper.go` total236 baris tidak punya caller lokal, tetapi API diekspor: simpan tanpa perubahan jika external-use evidence belum tersedia. Keputusan mempertahankan API adalah disposition sah, bukan completed deletion. Tidak menghapus legacy exported JWT helpers yang sengaja dipertahankan atau driver Oracle yang memang di-import hanya karena runtime utama PostgreSQL.

GA-09: perbarui bagian current AGENTS/README/config context yang menyebut HS256, token-only interceptor, Register token dan versi lama. `openspec/config.yaml` juga mengandung baseline historical; labeli jelas dan arahkan ke current specs. Jangan mengganti historical receipts atau mengubah main spec yang tidak terkait sebagai cleanup.

### 8. Invariant transaksi dan kontrak tetap

Tidak ada perubahan mutation matrix berikut; ini wajib menjadi regression, bukan orchestration baru:

| Flow | Mutation / evidence / replay |
| --- | --- |
| Register | Satu PENDING auth/profile/member + USER_REGISTERED audit + required pending event; tanpa session/token/keyed replay |
| CreateUser | Restricted auth/profile/member + USER_CREATED audit/event version1 + safe keyed result24h; password fingerprint tetap keyed dan replay melewati hashing |
| Login | Session/refresh/SESSION_CREATED audit satu tx; response credential sesudah commit, tanpa cached credential replay |
| ChangePassword | Password/version/auth_version + global revocation + required audit/outbox satu tx; login ulang, tanpa credential cache |
| ListUsers | Primary read-only RR authority/count/page/collections; tanpa mutation, audit sukses atau idempotency result |
| Other mutations | Existing no-op/replay/version/last-admin/system-role policy tidak berubah; refresh consumed reuse tetap commit revocation sebelum denial |

Lock order tetap idem -> last-admin/policy -> account/role-code -> user -> role -> application -> session, canonical IDs, memakai ORM transaction TryLock. Recheck dan writes memakai tx yang sama. Commit outcome unknown tidak di-retry; cancellation/panic/error mengakhiri tx dengan cleanup existing. Role/app permission changes menjaga sesi/auth_version; password/global revoke/status invalidation tetap scope lama. Semua37 descriptor/error mappings/locale, restricted Me/ChangePassword/Logout, EdDSA-only/issuer/audience ignored/access15m/session7d/skew30s dipertahankan.

## Risks / Trade-offs

- Compatibility input lebih luas pada consumer -> wajib producer-to-consumer regression dan hash proof; jangan memperluas pembuatan akun lewat efek samping.
- TLS remote menolak config lama -> kirim contoh/operator guidance bersama binary; release ditahan sampai DEP-01 actual evidence, tanpa plaintext rollback.
- Search tokenization berubah -> gunakan users baseline fixture dan cursor/filter/count regression, tanpa adopsi separator catalog.
- Dummy verification menambah beban denial -> GA-07 capacity gate mendahului GA-06.
- Forced RPC stop dapat membatalkan tx -> test rollback/connection reuse; tidak mengklaim semua commit failure pasti rollback.
- Log filename atau Go exported API dipakai di luar repo -> penghapusan hanya sesudah compatibility evidence; jika tidak ada, retain dan catat.

## Remediation roadmap and acceptance ledger

Semua baris scope grpc-auth backend, status **NOT_STARTED**. Estimasi developer-day, bukan komitmen jadwal. Source path/lines mengacu baseline audit dan harus diverifikasi ulang sebelum edit. Evidence per task: source identity/working diff, command, environment, waktu, expected/actual dan result; tidak menyertakan credential.

| ID | Bukti / klasifikasi | Fix dan prerequisite | Effort / regression | Verification / AC terkait |
| --- | --- | --- | --- | --- |
| GA-01 | Domain create vs login/current-password; confirmed/high | Compatibility predicates, preserve producer input | 1–2d / medium | Plus-email, Unicode dan legacy bytes -> Login/ChangePassword; AC-33/34, M-06/08 |
| GA-02 | PostgreSQL DSN raw interpolation; confirmed/high | Stdlib URL escaping | 0.5d / low | Parser round-trip, IPv6/timezone/redaction; M-09 |
| GA-03 | Raw token prefix text query; static/medium | Reproduce then minimal literal lexeme fix | 1–2d / medium | Dedicated PG punctuation + users baseline/cursor/total; M-06/09 |
| GA-04 | sslmode=disable; conditional remote/high | Explicit verified TLS config; operator target proof external | 1d + operator / medium | CA/hostname negatives, local compatibility; M-09, DEP-01 external |
| GA-05 | GracefulStop without RPC deadline; confirmed/medium | Bounded RPC drain, preserve worker/log joins | 0.5–1d / medium | Blocking RPC vs blocking sink, tx cancel/pool; M-07/09 |
| GA-06 | Unknown/ineligible skips verify; timing exploit unmeasured | Equivalent dummy work after GA-07 | 0.5–1d / low-medium | Verifier call count, denial/error/audit/rate order; M-01/07/10/11 |
| GA-07 | 64MiB/work, no concurrent bound; capacity risk | Measure then retain proof or smallest gate | 1–2d / medium | Burst RSS, all4 flows, cancel/panic/permit leak, replay; M-07/10 |
| GA-08 | Hard-coded text despite config; confirmed/medium | Independent format with legacy stdout alias | 0.5–1d / low | JSON/text/missing/stdout/invalid, redaction; M-11 |
| GA-09 | Current instructions contradict runtime; confirmed/medium | Reconcile current docs and prerequisites | 0.5–1d / low | Links/YAML/full-method/behavior matrix; M-05/06 |
| GA-10 | 53 internal +236 exported lines unused locally; low | Delete internal; exported removal only if compatible | 0.5d / low, external unknown | Whole-tree search, compile/tests, external usage receipt |
| GA-11 | MultiWriter duplicates files; confirmed/low | One existing rotation owner after collector check | 0.5–1d / medium | Write count, rotation/retention/compression, failure/close; M-11 |

Urutan: compatibility/DSN/search -> TLS/drain -> capacity lalu denial -> logger/docs -> verified cleanup. LOCAL-01..11 acceptance memakai GA IDs di atas; ID AC existing hanya referensi regression dan tidak ditandai selesai ulang. Backend TLS fixture dapat selesai tanpa target deployment; DEP-01 tidak menjadi task completion backend dan tidak dianggap PASS.

## Migration Plan

Tidak ada schema/data/password migration atau session invalidation baru. Implementasikan per kelompok kecil dengan regression sebelum kelompok berikutnya. Jalankan default/race/vet dan standalone; wiring menggunakan make build hanya pada fase apply. PostgreSQL suite hanya opt-in dedicated disposable DB, minimal dua physical connections/barriers untuk cancellation/lock regression; tidak memakai application DB atau Docker.

Saat apply, simpan receipt pada `evidence.md` change ini setelah verifikasi actual; tidak membuat receipt PASS di proposal. Bila DB/dependency tidak tersedia, gate terkait BLOCKED. External owner mengonfirmasi CA/hostname, collector dan package usage; actual release/rollback tetap DEP-01. Rollback memakai versi/config yang tetap memverifikasi transport dan menolak legacy/revoked credentials, bukan memulihkan plaintext, HS256, sesi lama atau auth_version lama. Artifact lengkap berarti siap direview, bukan semua risk/gate selesai.
