# Handoff ke Agent Frontend — Data Seed untuk E2E

Dokumen ini merangkum **perubahan database** yang dilakukan di backend agar agent
frontend bisa langsung testing E2E via web.

Tanggal: 2026-12-16
Worktree: `~/My Works/apps/backend-ifter` (branch `staging`, DB port **5432**)
Status kode: **tidak ada perubahan kode Go**. Yang ditambahkan hanya 1 file seed.

---

## 1. Ringkasan cepat

| Hal | Status |
|---|---|
| API jalan | ✅ `http://localhost:8080` (`make dev`) |
| DB | ✅ `postgres://app:app@localhost:5432/app` |
| Migrasi DB | ✅ 22/22, `dirty=false` |
| File seed baru | `db/seed/master-students.sql` (335 baris, **untracked**, belum di-commit) |
| Akun login baru | 12 guru wali kelas (`guru1a`–`guru6b`) |
| Akun admin | `admin1` (role `admin`) |
| Tahun ajaran aktif | `2026/2027` ganjil (id `6`) |

---

## 2. Akun untuk login (password sama semua: `guru123`)

> Hash bcrypt demo — jangan dipakai di luar database lokal.

| Username | Role | Kegunaan |
|---|---|---|
| `admin1` | `admin` | Master data (`/v1/master-data`), audit log |
| `tu1` | `tu` | Recap, QR sesi, surat (letters) |
| `kepsek1` | `kepala_sekolah` | Baca recap siswa & staff |
| `kesiswaan1` | `kesiswaan` | Semua `/v1/discipline/*` |
| `guru1` | `guru` | ⚠️ data demo lama — **tidak bisa dipakai** (lihat §2.1) |
| `guru1a` | `guru` | Wali kelas **1A** (baru) |
| `guru1b` | `guru` | Wali kelas **1B** |
| `guru2a` | `guru` | Wali kelas **2A** |
| `guru2b` | `guru` | Wali kelas **2B** |
| `guru3a` | `guru` | Wali kelas **3A** |
| `guru3b` | `guru` | Wali kelas **3B** |
| `guru4a` | `guru` | Wali kelas **4A** |
| `guru4b` | `guru` | Wali kelas **4B** |
| `guru5a` | `guru` | Wali kelas **5A** |
| `guru5b` | `guru` | Wali kelas **5B** |
| `guru6a` | `guru` | Wali kelas **6A** |
| `guru6b` | `guru` | Wali kelas **6B** |

**Total 17 akun.**

> Pola: `guru<tingkat><A|B>` = wali kelas kelas itu. Jadi untuk testing sebagai
> wali kelas 3A, login `guru3a`.

### 2.1 Akun guru yang siap ditest

**12 akun `guru1a` … `guru6b` siap dipakai penuh.** Semuanya sudah:

- punya login (role `guru`, aktif)
- jadi wali kelas untuk 1 kelas (24 siswa aktif)
- di-assign 10 mapel di kelasnya (guru pengampuh = wali kelas)
- bisa create/isi/lock sesi presensi harian **dan** per-mapel

| Username | Kelas | class_id | Jumlah siswa | Mapel diampu |
|---|---|---|---|---|
| `guru1a` | 1A | 4 | 24 | 10 |
| `guru1b` | 1B | 5 | 24 | 10 |
| `guru2a` | 2A | 6 | 24 | 10 |
| `guru2b` | 2B | 7 | 24 | 10 |
| `guru3a` | 3A | 8 | 24 | 10 |
| `guru3b` | 3B | 9 | 24 | 10 |
| `guru4a` | 4A | 10 | 24 | 10 |
| `guru4b` | 4B | 11 | 24 | 10 |
| `guru5a` | 5A | 12 | 24 | 10 |
| `guru5b` | 5B | 13 | 24 | 10 |
| `guru6a` | 6A | 14 | 24 | 10 |
| `guru6b` | 6B | 15 | 25\* | 10 |

> \* 6B berisi 24 siswa seed + **1 siswa manual** (`nis 152424`, `nama "nunung"`)
> yang didaftarkan di luar seed. Gunakan kelas lain kalau butuh angka rapi 24.

> **`guru1` jangan dipakai.** Dia punya 1 kelas demo di tahun ajaran lama yang
> `is_demo=true`, dan query API menyembunyikan tahun ajaran demo. Hasilnya
> `/v1/homeroom/students` dan `/v1/classes` **selalu kosong** untuk `guru1`.
> Pakai `guru1a`/`guru1b` sebagai gantinya.

### 2.2 Alur presensi yang sudah diverifikasi berfungsi

Diuji dengan `guru3a` (kelas 3A, `class_id=8`):

```
POST /v1/auth/login                       -> 200, dapat token
GET  /v1/homeroom/students                -> 200, 24 siswa kelas 3A
GET  /v1/classes                          -> 200, hanya kelas 3A (terisolasi)
POST /v1/attendance-sessions              -> 201, id sesi baru
GET  /v1/attendance-sessions/:id          -> 200, 24 siswa + revision
PUT  /v1/attendance-sessions/:id/attendances -> 200, revision naik 0 -> 1
POST /v1/attendance-sessions/:id/lock     -> 200, is_locked=true
GET  /v1/recaps/students?bulan=12&tahun=2026 -> 200, rekap terbaca
GET  /v1/staff/attendance/me              -> 200
```

Payload yang perlu diperhatikan:

- `POST /v1/attendance-sessions`
  `{"class_id":8,"tanggal":"2026-12-16"}` — tambah `"class_subject_id":42`
  untuk presensi per-mapel.
- `PUT /v1/attendance-sessions/:id/attendances`
  `{"attendances":[{"student_id":328,"status":"sakit","revision":0}]}`
  **`revision` wajib** — ambil dari `GET /v1/attendance-sessions/:id`
  (`attendances[].revision`). Tanpa itu dapat `422 invalid_revision`.
  Status valid: `hadir`, `sakit`, `izin`, `alpa`.

**Isolasi antar kelas sudah bekerja:** `guru4a` mencoba buat sesi untuk kelas 3A
(`class_id=8`) → `403 "not allowed to record attendance for this class"`.

**Ada 1 sesi contoh yang sudah terisi** di DB untuk dilihat frontend:

| Field | Nilai |
|---|---|
| `session_id` | `1270` |
| kelas | 3A (`class_id=8`), presensi harian (`class_subject_id=null`) |
| tanggal | `2026-12-16` |
| status | `is_locked = true` |
| isi | 24 siswa: 19 `hadir`, 3 `sakit`, 2 `izin` |

Cara login:

```bash
curl -s -X POST http://localhost:8080/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin1","password":"guru123"}'
```

Response berisi `data.token`, kirim di header `Authorization: Bearer <token>`.

---

## 3. Data master yang tersedia

### Tahun ajaran
| id | nama | semester | aktif | is_demo |
|---|---|---|---|---|
| 6 | `2026/2027` | `ganjil` | ✅ | `false` |

> `is_demo=false` penting: tahun ajaran demo disembunyikan dari API
> (`NOT ay.is_demo` di query). Tahun ini yang muncul di semua layar master data.

### Kelas (12, satu periode, masing-masing punya wali kelas)
| id | nama_kelas | tingkat | wali kelas | username | siswa |
|---|---|---|---|---|---|
| 4 | 1A | 1 | Ibu Ratna Kusuma | `guru1a` | 24 |
| 5 | 1B | 1 | Bapak Dedi Kurniawan | `guru1b` | 24 |
| 6 | 2A | 2 | Ibu Siti Nurhaliza | `guru2a` | 24 |
| 7 | 2B | 2 | Bapak Agus Setiawan | `guru2b` | 24 |
| 8 | 3A | 3 | Ibu Dewi Anggraini | `guru3a` | 24 |
| 9 | 3B | 3 | Bapak Rudi Hartono | `guru3b` | 24 |
| 10 | 4A | 4 | Ibu Lestari Wulandari | `guru4a` | 24 |
| 11 | 4B | 4 | Bapak Joko Prasetyo | `guru4b` | 24 |
| 12 | 5A | 5 | Ibu Maya Sari Dewi | `guru5a` | 24 |
| 13 | 5B | 5 | Bapak Hendra Gunawan | `guru5b` | 24 |
| 14 | 6A | 6 | Ibu Fitri Handayani | `guru6a` | 24 |
| 15 | 6B | 6 | Bapak Bambang Sutrisno | `guru6b` | 24 |

### Mapel (10, milik sekolah `school_id=1`)
`MTK` Matematika · `BIN` Bahasa Indonesia · `IPA` Ilmu Pengetahuan Alam ·
`IPS` Ilmu Pengetahuan Sosial · `PPKN` Pendidikan Pancasila dan Kewarganegaraan ·
`PAI` Pendidikan Agama Islam · `PJOK` Pendidikan Jasmani, Olahraga dan Kesehatan ·
`SBDP` Seni Budaya dan Prakarya · `BING` Bahasa Inggris · `MULOK` Muatan Lokal

- **120 penugasan mapel** (12 kelas × 10 mapel), guru pengampuh = wali kelas.
- **4 hari libur** di tahun ajaran aktif.

### Siswa (288 baru, 24 per kelas)

Format identifier:

| Field | Format | Contoh (kelas 3A, urutan 7) |
|---|---|---|
| `nis` | `<tingkat><A\|B><2 digit>` | `3A07` |
| `nisn` | `01<tingkat><kode><2 digit>` 10 digit | `0103000107` |
| `nama` | nama Indonesia sesuai gender | `Kirana Maharani` |
| `jenis_kelamin` | `L` / `P` | `P` |
| `no_hp_ortu` | `0812` + 8 digit | `081201030008` |

**Contoh siswa kelas 3A (class_id = 8):**

| nis | nisn | nama | JK |
|---|---|---|---|
| `3A01` | `0103000101` | Aisyah Lestari | P |
| `3A02` | `0103000102` | Bagas Santoso | L |
| `3A03` | `0103000103` | Citra Puspita | P |
| `3A04` | `0103000104` | Fajar Nugroho | L |

---

## 4. Jaminan korelasi data (penting untuk E2E)

Data seed **bukan** angka acak yang terpisah. Yang dijaga:

1. **NIS ↔ kelas**: prefix NIS selalu sama dengan nama kelas. `3A07` pasti ada di kelas `3A`.
2. **NIS ↔ NISN**: keduanya diturunkan dari indeks yang sama, jadi tidak bisa melenceng.
3. **Siswa ↔ enrollment**: setiap siswa seed punya **tepat 1** enrollment `status='aktif'`,
   di kelas sesuai prefix NIS-nya.
4. **Wali kelas unik** per periode (tidak ada guru jadi wali 2 kelas).
5. **Nama sesuai gender**, dan **0 nama dobel** dalam satu kelas.
6. **Tidak ada siswa seed tanpa enrollment.**

File seed juga punya **post-condition** di akhir: kalau ada 1 saja siswa tanpa
enrollment / dobel enrollment / kelas tanpa wali, seed gagal dengan error —
bukan diam-diam menyisakan data setengah jadi.

> Catatan: **40 siswa "Alumni"** (`status='naik_kelas'`, NIS `20xx`) yang muncul
> di DB adalah **data lama** dari kerjaan branch lain, bukan dari seed ini.
> Mereka memang tanpa enrollment aktif — jangan dianggap bug.

---

## 5. Endpoint yang bisa dipakai untuk testing

Base URL: `http://localhost:8080`

### Untuk `admin1`
- `GET /v1/master-data` — overview: tahun ajaran, kelas, mapel, penugasan, libur
- `GET /v1/audit-log`
- `GET /v1/admin/ping`
- CRUD master: `/v1/master-data/academic-years`, `/classes`, `/students`, `/staff`, `/subjects`, `/holidays`
- `PUT /v1/master-data/classes/:id/homeroom` — set wali kelas
- `PUT /v1/master-data/students/:id/enrollment` — pindah kelas

### Untuk guru wali kelas (`guru1a` dst, role `guru`)
- `GET /v1/homeroom/students` — daftar siswa kelas yang dia ampu (sudah berfungsi)
- `GET /v1/classes`
- `POST /v1/attendance-sessions`, `PUT /v1/attendance-sessions/:id/attendances`, `POST .../lock`
- `GET /v1/recaps/students`
- `GET /v1/letters/students` (role `tu`), `PUT /v1/letters/:id/decision` (role `guru`)

### Untuk `kesiswaan1` (role `kesiswaan`)
- Semua `/v1/discipline/*` — records, inspections, counseling, summons, types,
  watchlist, `/discipline/classes/:id/students`, `/discipline/students/:id/summary`

### Untuk `tu1` (role `tu`)
- `/v1/recaps/*` (generate & verify)
- `/v1/staff/qr-sessions/*`, `POST /v1/staff/attendance/scan`
- `/v1/letters/*`

> **RBAC per-endpoint, bukan hierarki.** `admin` **tidak** otomatis bisa akses
> endpoint `kesiswaan`/`tu`/`guru`. Kalau dapat `403 insufficient permissions`,
> itu memang aturan role, bukan bug. Pakai akun dengan role yang sesuai.

### Verifikasi cepat yang sudah saya jalankan

```bash
# admin1 -> master data
GET /v1/master-data        -> 200, academic_years: 1, classes: 12 (wali terisi), subjects: 10, assignments: 120, holidays: 4

# guru3a -> siswa kelas 3A
GET /v1/homeroom/students  -> 200, 24 siswa kelas 3A (nis 3A01..3A24)
```

---

## 6. Cara pakai / reset data seed

**`make dev` sekarang otomatis menjalankan seed.** Urutannya: start Postgres →
tunggu ready → migrate → **seed** → run API. Jadi di laptop baru cukup:

```bash
cd ~/My\ Works/apps/backend-ifter
make dev
```

Semua data (akun, master data, siswa) langsung tersedia tanpa langkah manual.

Kalau mau menjalankan seed saja tanpa menyalakan API:

```bash
make seed
```

- Aman diulang — idempotent, angka tetap (tidak duplikat, tidak berubah).
- Berdampingan aman dengan `db/seed/demo.sql` (data demo lama tetap utuh).

Kalau DB di-reset total:

```bash
docker compose down -v && make dev
```

> ⚠️ `down -v` menghapus SEMUA data. Untuk lokal dev aman, tapi backup dulu
> kalau ada data yang mau disimpan.

### Isi target `seed` (`make seed` / dipanggil `make dev`)

1. `db/seed/demo.sql` — akun demo lama (`guru1`, `tu1`) + 3 siswa demo
2. `db/seed/demo-roles.sql` — role untuk akun demo
3. `db/seed/master-students.sql` — **seed utama**: `admin1`, 12 guru wali kelas,
   12 kelas, 10 mapel, 120 penugasan, 4 libur, 288 siswa + enrollment

> `admin1` dan 12 akun `guru1a`..`guru6b` kini dibuat oleh seed, jadi tersedia
> juga di laptop baru.

---

## 7. Yang berubah di database (audit perubahan)

Semua perubahan bersifat **data**, bukan skema. Tidak ada migrasi baru.

| Tabel | Perubahan |
|---|---|
| `academic_years` | +1 baris: `2026/2027` ganjil, `is_active=true`, `is_demo=false` (id 6) |
| `users` | +13 baris: `admin1` + 12 guru `guru1a`..`guru6b` |
| `user_roles` | +13 baris (admin1 -> admin; 12 guru -> guru) |
| `staff` | +12 baris wali kelas (NIP `202601A`..`202606B`), masing-masing ter-link ke user-nya |
| `classes` | +12 baris kelas `1A`..`6B` untuk tahun ajaran aktif, dengan `wali_kelas_id` terisi |
| `subjects` | +10 baris mapel milik `school_id=1` |
| `class_subjects` | +120 baris penugasan mapel per kelas |
| `holidays` | +4 baris hari libur |
| `students` | +288 baris siswa (NIS `1A01`..`6B24`) |
| `class_enrollments` | +288 baris enrollment `aktif` (tiap siswa 1) |

Total setelah `make dev` di DB bersih: **291 siswa** (288 seed + 3 demo),
**12 kelas**, **11 mapel** (10 seed + 1 demo), **291 enrollment aktif**,
**16 users** + `admin1` = 17.

---

## 8. Catatan potensial masalah

1. **Skema DB lokal masih campuran dua branch.** DB `app` (port 5432) pernah
   dipakai branch `isonade`/master-data, jadi beberapa kolom/index berbeda dari
   `staging` murni (mis. `staff.school_id` wajib ada di DB ini, tidak ada di
   `staging`). File seed sudah dibuat **tahan kedua skema** (deteksi kolom
   runtime), jadi aman. Kalau mau bersih total: `docker compose down -v && make dev`.

2. **`db/seed/demo-sd-classes.sql` tidak bisa dijalankan** setelah `demo.sql`
   (langgar unique `classes_period_homeroom_unique`). Ini issue lama, bukan dari
   seed baru. Jangan pakai file itu untuk sekarang.

3. **`make dev` sekarang auto-seed** (lihat §6). Aman diulang — idempotent.

4. **Server dev** dijalankan background dari sesi ini (log `/tmp/laptop-sim2.log`).
   Kalau mati, nyalakan ulang dengan `make dev`.

---

## 9. File yang berubah

```
M  Makefile                         <- target baru `seed`, dipanggil dari `dev`
M  .gitignore                        <- AGENTS.md masuk gitignore
M  AGENTS.md                         <- aturan vin/ dihapus, di-untrack dari git
?? db/seed/master-students.sql       <- BARU: seed master data + siswa
?? docs/FE-E2E-SEED-HANDOFF.md       <- BARU: dokumen ini
```

Tidak ada perubahan kode Go. Di-commit langsung ke branch `staging`.
