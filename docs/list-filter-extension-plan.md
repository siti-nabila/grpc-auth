# Plan Filter Tambahan untuk Consumer rest-orc

Tanggal: 23 Oktober 2026

Status: rencana, belum diimplementasikan. Scope perubahan saat ini hanya dokumen; protobuf, dependency, query, migration, dan database belum diubah.

## Tujuan

Tambahkan filter yang diminta rest-orc tanpa mengubah behavior request existing:

| RPC | Filter baru | Sumber data | Semantik |
| --- | --- | --- | --- |
| UserService.ListUsers | country_code | profile.country_code | Exact match kode panggilan telepon tersimpan, misalnya +62; bukan ISO country code |
| RoleService.ListRoles | created_from / created_before | role.created_at | Awal inklusif, akhir eksklusif |
| RoleService.ListRoles | updated_from / updated_before | role.updated_at | Awal inklusif, akhir eksklusif |
| PermissionService.ListPermissions | code | permissions.code | Exact match case-sensitive kode permission penuh; berbeda dari keyword search |

REST tidak mengekspos filter ini sebelum contract/backend dipublikasikan dan consumer mengadopsinya. Acuan consumer: [aturan validasi rest-orc](../../rest-orc/docs/grpc-auth-validation-rules.md).

## Baseline yang Diverifikasi

- UserListFilter saat ini berisi CreatedFrom, CreatedTo, RoleCodes, Statuses, ApplicationCode; country_code baru tersedia sebagai field hasil/profil, belum sebagai filter.
- CatalogQuery dan ListRoles handler saat ini hanya memetakan ApplicationCode dan Statuses sebagai filter role. created_at/updated_at sudah dapat dipilih/sort, tetapi belum dapat difilter tanggal.
- ListPermissions memetakan application_code; code saat ini dapat dicari melalui keyword, belum menjadi filter exact terpisah.
- Semua filter baru harus diterapkan sebelum count, cursor, offset, dan limit. Jangan menyaring page hasil di rest-orc atau di Go setelah pagination.

## Contract Additive di api-contracts

1. Inspeksi proto source dan field number terbaru di repository api-contracts sebelum memilih nomor field. Tambahkan field optional/presence-aware pada request/filter existing; jangan rename field, mengubah tipe/nomor existing, atau membuat proto duplikat di grpc-auth.
2. Tambahkan optional string country_code pada UserFilter yang dipakai ListUsers.
3. Tambahkan optional Timestamp created_from/created_before/updated_from/updated_before pada filter ListRoles. Timestamp adalah instant UTC; konversi tanggal lokal merupakan tanggung jawab adapter REST.
4. Tambahkan optional string code pada ListPermissionsRequest atau filter typed existing bila tersedia saat implementasi. Pilih bentuk terkecil yang konsisten dengan proto saat itu; dokumentasikan nomor field final dalam change implementasi.
5. Omitted mempertahankan query existing. Explicit string kosong ditolak agar dapat dibedakan dari omitted. Update source proto lalu regenerate dengan toolchain repository contract; generated file tidak diedit manual.
6. Publish api-contracts dan pin grpc-auth/rest-orc setelah implementasi/verifikasi sesuai permintaan terpisah. Workspace lokal saja tidak membuktikan distribusi contract siap. Verifikasi GOWORK=off setelah versi tersedia.

## Validasi dan Kombinasi Filter

- country_code mengikuti validator domain profil existing dan pola `^\+[1-9][0-9]{0,2}$` (2–4 karakter termasuk +). Nilai disamakan dengan bentuk penyimpanan canonical yang disepakati (+ lalu digit); lookup exact pada nilai tersimpan, tanpa mengubah/memperbaiki record lama. Karena kolom ini kode panggilan telepon, beberapa negara dapat berbagi nilainya. Omitted tidak menambah kondisi; NULL atau bentuk legacy berbeda tidak otomatis dianggap cocok.
- created/updated bound menerima Timestamp valid. Masing-masing pasangan memerlukan from < before jika kedua sisi hadir. Satu sisi diperbolehkan. Rentang created dan updated dapat dipakai bersama dan dikombinasikan AND.
- code memakai validator permission code existing, exact dan tanpa wildcard, maksimal 150 karakter. Kode valid yang tidak terdaftar menghasilkan page kosong, bukan error target not found. Jangan lowercase/memotong nilai untuk menyamarkan input invalid.
- Gabungkan filter baru dengan application_code, statuses, role filter, dan grouped keyword search menggunakan AND. OR internal keyword search/status tidak boleh memperlebar scope authorization atau filter baru.
- Field date NULL tidak cocok ketika bound terhadap field tersebut aktif. Request tanpa filter tanggal mempertahankan behavior NULL existing.
- Invalid filter memakai catalog validation existing dan structured error encoding; HTTP status tersedia sebagai ErrorInfo.metadata.http_status. Jangan menambah ad-hoc message atau mengubah error code existing.

## Mapping REST Setelah Backend Siap

| Query REST | Mapping protobuf |
| --- | --- |
| country_code=+62 | UserFilter.country_code; tanda + wajib URL-encoded sebagai %2B |
| created_from=2026-10-01 | Awal 1 Oktober Asia/Jakarta → created_from UTC |
| created_to=2026-10-23 | Awal 24 Oktober Asia/Jakarta → created_before UTC |
| updated_from / updated_to | Konversi yang sama menuju updated_from / updated_before |
| code=clm.contract.read | Exact permission code |

Nama REST selalu xxx_from/xxx_to dan format YYYY-MM-DD; xxx_to inklusif. Nama before pada protobuf menyatakan batas eksklusif. REST from=to mencakup satu hari dan menghasilkan dua instant berbeda; from>to ditolak. Konversi akhir memakai penambahan satu tanggal kalender, bukan asumsi durasi hard-coded. Endpoint list, permission, namespace, DTO, dan default sort existing dipertahankan.

## Implementasi grpc-auth

1. Handler: map presence field baru ke filter domain, validasi transport Timestamp, dan teruskan context/identity terverifikasi.
2. Domain: tambahkan field typed/pointer yang diperlukan pada UserListFilter dan filter catalog yang sesuai. Batasi tanggal hanya untuk RoleCatalog dan exact code hanya untuk PermissionCatalog; catalog lain tidak memperoleh filter generik tanpa kebutuhan.
3. Reader: pakai API ORM existing, binding parameter, dan allowlist untuk profile.country_code, role timestamps, serta permissions.code. Gunakan predicate yang sama pada total dan data page. Jika API ORM tidak mencukupi, catat gap terlebih dahulu; jangan bypass dengan raw SQL.
4. Cursor: masukkan presence dan nilai normalized semua filter baru pada binding/hash. Cursor dari user/method/filter berbeda harus ditolak. Pertahankan byte/hash cursor request lama bila seluruh filter baru omitted; bila format existing tidak bisa diperluas tanpa mengubah hash lama, buat versi cursor baru dan parser compatibility eksplisit. Numeric cursor legacy tidak boleh melewati binding filter baru; tolak saat filter baru aktif.
5. Pertahankan snapshot protected read, service method/namespace allowlist, current user/session/permission gate, quota, projection, urutan sort, NULLS LAST, dan tie-breaker ID. Filter baru tidak memberi permission baru.
6. Tinjau query plan/index dalam fixture yang diizinkan. Index tambahan hanya jika evidence menunjukkan kebutuhan; migration disiapkan terpisah dan tidak dijalankan pada database aplikasi tanpa permintaan eksplisit. Tidak ada backfill/normalisasi data lama dalam scope filter ini.

## Verifikasi dan Acceptance

Semua test baru berada di root tests/ sesuai AGENTS.md grpc-auth. Unit/integration default memakai mock, fake, atau ORM dry-run; tidak membuka database/network nyata.

- Handler: omitted, empty, valid/invalid country code/permission code, invalid Timestamp, satu sisi rentang, rentang terbalik, mapping UTC, serta context/error propagation.
- Reader: predicate exact dan timestamp terikat parameter; filter diterapkan pada count dan page yang sama sebelum limit/cursor. Uji kombinasi keyword OR dengan filter AND, NULL field, dan semua filter existing.
- Result: country code hanya memilih user cocok; tanggal boundary from termasuk dan before tidak termasuk; unknown permission menghasilkan empty page yang valid; total tidak berubah menjadi jumlah item halaman.
- Cursor: pagination beberapa halaman untuk seluruh default sort, tie values/NULL, next_cursor, ganti filter dan lintas method/user ditolak, serta serialized cursor lama tetap diterima ketika filter baru omitted. Uji numeric cursor dengan filter baru ditolak.
- Security: permission/namespace tidak berubah, data target tidak bocor sebelum authorization, malformed input dan failure dependency tetap memakai error catalog.
- Jalankan targeted tests, go test ./..., go vet ./..., dan diff check. Race detector bila implementasi menyentuh shared state/concurrency. Database verification opt-in terpisah hanya pada fixture/database test yang disetujui; tidak menjalankan Docker atau database aplikasi sebagai bagian plan ini.
- Sesudah versi contract published tersedia, verifikasi grpc-auth dan rest-orc dengan GOWORK=off, lalu aktifkan query baru di consumer. Sebelum itu consumer tetap menolak ketiga kelompok filter.

## Checklist Implementasi Berikutnya

- [ ] Tetapkan field number dan perubahan proto additive di api-contracts.
- [ ] Tambahkan handler/domain/reader filter dan cursor compatibility di grpc-auth.
- [ ] Tambahkan tests success, boundary, error, permission, dan regression cursor lama.
- [ ] Evaluasi index dengan evidence; siapkan migration hanya bila dibutuhkan.
- [ ] Publish/pin contract dan verifikasi di luar workspace lokal.
- [ ] Aktifkan mapping query serta acceptance tests rest-orc.

## Acuan Source

- [UserListFilter](../internal/repositories/domain/user.go)
- [Normalisasi dan cursor users](../internal/repositories/domain/user_list.go)
- [Query users](../internal/repositories/reader/user_list_query.go)
- [CatalogQuery dan validasi](../internal/repositories/domain/catalog.go)
- [Cursor catalog](../internal/repositories/domain/catalog_cursor.go)
- [Reader catalog](../internal/repositories/reader/catalog.go)
- [Handler roles](../internal/handler/role_read.go)
- [Handler permissions](../internal/handler/catalog.go)
- [Keyword search existing](catalog-keyword-search.md)
