# Proposal

## Why

Audit 26 November 2026 menemukan input credential yang dapat dibuat tetapi ditolak Login, connection string yang tidak meng-escape credential, serta konstruksi query pencarian yang perlu dibuktikan terhadap PostgreSQL. Change ini menutup defect tersebut dan menyusun hardening serta penghapusan debt berdasarkan bukti, tanpa mengganti arsitektur atau kontrak publik.

## What Changes

- GA-01: satukan aturan credential yang memang sama dan pastikan credential yang sudah diterima producer dapat digunakan untuk Login/ChangePassword; jangan mempersempit akun existing diam-diam.
- GA-02/03: gunakan escaping connection string dari stdlib dan perbaiki parser search setelah reproduksi terkontrol, dengan regression users-search existing.
- GA-04/05: tambahkan konfigurasi TLS PostgreSQL yang terverifikasi dan batas drain RPC. Pertahankan keputusan existing bahwa shutdown menunggu synchronous log write dan join worker; tidak menjanjikan bounded total shutdown.
- **BREAKING (konfigurasi remote saja):** host PostgreSQL remote tidak lagi boleh memakai plaintext atau mode TLS tanpa verifikasi. Operator harus mengisi mode/CA yang sesuai sebelum cutover; konfigurasi lokal dan kontrak RPC tetap kompatibel.
- GA-06/07: buktikan perbedaan password-verification work serta ukur kapasitas Argon2 sebelum memilih pembatas concurrency paling kecil. Pertahankan hash format, angka quota, dan generic login denial.
- GA-08/11: hormati mode logger existing dan gunakan satu jalur rotasi file setelah memeriksa kompatibilitas collector.
- GA-09/10: selaraskan instruksi current dengan runtime dan hapus helper internal yang terbukti tanpa caller. Penghapusan API `pkg/database` yang diekspor tetap bergantung bukti consumer; tanpa bukti, pertahankan API tersebut.
- Semua task implementasi dimulai unchecked. Hasil audit bukan bukti remediation selesai.

## Capabilities

### New Capabilities

- `service-runtime-hardening`: escaping konfigurasi database, TLS PostgreSQL, bounded RPC drain, dan verifikasi kapasitas kerja credential.

### Modified Capabilities

- `login-session-issuance`: kompatibilitas credential lintas producer/consumer dan equivalent verification work pada generic denial.
- `user-list-sorting`: input keyword aman terhadap sintaks text-search PostgreSQL dengan semantik pencarian users tetap kompatibel.
- `local-runtime-metrics`: mode logger terpisah dan satu writer rotasi file, tanpa mengubah schema telemetry maupun lifecycle synchronous write.

## Impact

Owner backend adalah grpc-auth. Area terdampak: `internal/repositories/domain`, auth/user features, `internal/configs`, `pkg/database`, `pkg/logger`, tests yang sesuai, `AGENTS.md`, README, dan dokumentasi operasi. Traceability GA-01..11, estimasi, prerequisite, serta acceptance ledger berada di [design](design.md); urutan kerja berada di [tasks](tasks.md).

Full RPC yang berubah pada validation/work path: `/user.v1.UserService/Register`, `/user.v1.UserService/CreateUser`, `/user.v1.UserService/Login`, `/auth.v1.AuthService/ChangePassword`, dan `/user.v1.UserService/ListUsers`. Runtime database/logging/drain berlaku pada seluruh 37 unary RPC existing. Exact service/user/namespace/permission checks, restricted allowlist, primary snapshot, version/idempotency/audit/outbox, EdDSA/TTL, descriptor/field number, locale, dan error catalog tetap dipertahankan. Tidak ada RPC, tabel, migration, error catalog, atau dependency baru yang direncanakan.

Scope existing/MVP_REQUIRED adalah perbaikan backend dan regression keamanan/transaksi. Bukti actual CA/hostname PostgreSQL, collector, dan consuming client adalah pekerjaan owner environment; deployment tetap hanya melalui Phase 6 DEP-01. Proposal ini tidak menjalankan deployment atau mengubah sibling api-contracts/rest-orc/ORM. Jika gap dependency/contract terbukti, task terkait BLOCKED dan scope terpisah diperlukan.

Non-goals: distributed limiter, broker/relay, multi-replica experiment, UI, reset-password, hash-policy baru, framework transaksi/logger, generic credential engine, serta cleanup repository yang tidak terkait. API exported dan nama file log tidak dihapus/diubah tanpa compatibility evidence. TLS remote adalah target keamanan yang memerlukan konfigurasi operator eksplisit; fixture hijau bukan izin cutover.
