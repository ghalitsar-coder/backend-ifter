# DDS — Database Design Specification
## Backend Ifter · Sistem Presensi & Kedisiplinan SD Islam Bakti Asih

> **Dokumen ini adalah sumber tunggal untuk struktur database.**
> Ditujukan untuk konsumsi manusia maupun AI/LLM yang akan melakukan analisis,
> pembuatan query, atau pengembangan fitur lanjutan.
>
> | Atribut | Nilai |
> |---|---|
> | DBMS | PostgreSQL 16 |
> | Total tabel | 23 |
> | Total migrasi | 7 (000001–000007) |
> | Sumber | `db/migrations/*.up.sql` |
> | Multi-tenant | Ya — boundary `schools.id` |
> | Query layer | sqlc (`db/query/*.sql` → `internal/db/`) |
> | Versi DDS | 1.0 · state setelah migrasi `000007` |

---

## 1. Konteks Sistem

Backend Go (Gin + pgx + sqlc) untuk operasional sekolah dasar:

- **Presensi siswa** — per kelas (harian) atau per kelas+mapel
- **Presensi pegawai** — via QR code yang berotasi, dikelola TU
- **Rekap** — agregasi bulanan, dikunci setelah diverifikasi TU
- **Kedisiplinan** — pencatatan pelanggaran oleh kesiswaan
- **Bimbingan Konseling (BK)** — sesi konseling & surat panggilan orang tua

### Peran (dari tabel `roles`, di-seed migrasi 000002)

| `kode` | Nama | Kewenangan |
|---|---|---|
| `admin` | Administrator | Kelola akun, peran, master data |
| `tu` | Tata Usaha | Lihat semua presensi, koreksi absen pegawai, buat & verifikasi rekap |
| `kesiswaan` | Kesiswaan | Pemeriksaan kedisiplinan, kelola jenis pelanggaran, BK, surat panggilan |
| `guru` | Guru | Isi absen siswa pada kelas/mapel yang diampu |
| `kepala_sekolah` | Kepala Sekolah | Read-only seluruh data & rekap |

### Aturan multi-tenancy (WAJIB dipatuhi)

1. Boundary tenant adalah `schools.id`.
2. `users` dan `academic_years` membawa `school_id`.
3. Setiap access token JWT membawa claim `school_id`.
4. **Sumber `school_id` hanya dari claim token** — tidak pernah dari body atau
   query string.
5. Alur: handler baca claim → service → repository sebagai parameter query.
6. Record milik sekolah lain harus terlihat seperti "tidak ada" (→ `404`),
   bukan `403`.
7. Tabel yang lahir sebelum tenancy (`students`, `qr_sessions`) punya unique key
   global — perlu di-scope saat modulnya dibangun ulang.

---

## 2. Peta Domain

| Domain | Tabel |
|---|---|
| **Identity** | `schools`, `users`, `roles`, `user_roles`, `staff` |
| **Academic** | `academic_years`, `holidays`, `classes`, `subjects`, `class_subjects`, `students`, `class_enrollments` |
| **Attendance (siswa)** | `attendance_sessions`, `student_attendances` |
| **QR / Attendance (pegawai)** | `qr_sessions`, `staff_attendances` |
| **Rekap** | `staff_attendance_recaps`, `student_attendance_recaps` |
| **Discipline** | `violation_types`, `discipline_inspections`, `student_violations` |
| **Bimbingan Konseling** | `counseling_records`, `parent_summons` |

---

## 3. Diagram Relasi (ringkas)

```
schools 1─┬─< users >─┬─< user_roles >── roles
          │           └─< qr_sessions
          ├─< academic_years >─┬─< holidays
          │                    └─< classes >─┬─< class_enrollments >── students
          │                                 ├─< class_subjects >── subjects
          │                                 │         │
          │                                 │         └── staff (teacher)
          │                                 └─< attendance_sessions >─< student_attendances
          │                                            │
          │                                            └── class_subjects (FK komposit)
          ├─< violation_types >─< student_violations >─< discipline_inspections >── classes
          ├─< counseling_records >── students, staff(counselor)
          └─< parent_summons >── students, staff(created_by)

staff 1─< staff_attendances >── qr_sessions (masuk/pulang)
staff 1─< staff_attendance_recaps
students 1─< student_attendance_recaps >── classes
```

---

## 4. Spesifikasi Tabel

### 4.1 `schools` — Tenant root

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `npsn` | VARCHAR(8) | NO | — | Nomor Pokok Sekolah Nasional, **UNIQUE**, harus 8 digit angka |
| `nama` | VARCHAR(120) | NO | — | Nama sekolah |
| `jenjang` | VARCHAR(20) | NO | — | Jenjang pendidikan (mis. `SD`) |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `uq_schools_npsn UNIQUE(npsn)`,
`chk_schools_npsn CHECK (npsn ~ '^[0-9]{8}$')`

**Data seed:** `id=1, npsn='00000000', nama='SD Islam Bakti Asih', jenjang='SD'`

---

### 4.2 `users` — Akun login

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `username` | VARCHAR(254) | NO | — | **UNIQUE**. Diubah dari 50→254 (000003); saat registrasi memakai email admin |
| `password_hash` | VARCHAR(255) | NO | — | Hash password |
| `is_active` | BOOLEAN | NO | `TRUE` | — |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |
| `school_id` | BIGINT | NO | — | FK → `schools.id` `ON DELETE RESTRICT` (ditambah 000003) |

**Constraints:** `uq_users_username UNIQUE(username)`,
`uq_users_id_school UNIQUE(id, school_id)` ← dipakai FK komposit `qr_sessions`

**Index:** `idx_users_school_id (school_id)`

---

### 4.3 `roles` — Master peran

| Kolom | Tipe | Null | Default |
|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — |
| `kode` | VARCHAR(30) | NO | — **UNIQUE** |
| `nama` | VARCHAR(60) | NO | — |
| `deskripsi` | TEXT | YES | — |
| `created_at` | TIMESTAMPTZ | NO | `now()` |

**Seed:** `admin`, `tu`, `kesiswaan`, `guru`, `kepala_sekolah`.

---

### 4.4 `user_roles` — Pivot user↔role

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `user_id` | BIGINT | NO | — | FK → `users.id` `ON DELETE CASCADE` |
| `role_id` | BIGINT | NO | — | FK → `roles.id` `ON DELETE RESTRICT` |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `uq_user_roles UNIQUE(user_id, role_id)` · **Index:** `idx_user_roles_role_id`

*(Satu user boleh punya banyak role.)*

---

### 4.5 `staff` — Data pegawai

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `user_id` | BIGINT | YES | — | FK → `users.id` `ON DELETE SET NULL`; **UNIQUE** (1 user = maks 1 staff) |
| `nip` | VARCHAR(30) | YES | — | **UNIQUE** |
| `nama` | VARCHAR(100) | NO | — | — |
| `jabatan` | VARCHAR(50) | YES | — | — |
| `no_hp` | VARCHAR(20) | YES | — | — |
| `is_active` | BOOLEAN | NO | `TRUE` | — |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

---

### 4.6 `academic_years` — Tahun ajaran / semester

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `nama` | VARCHAR(20) | NO | — | mis. `2025/2026` |
| `semester` | VARCHAR(10) | NO | — | `ganjil` \| `genap` |
| `tgl_mulai` | DATE | NO | — | — |
| `tgl_selesai` | DATE | NO | — | — |
| `is_active` | BOOLEAN | NO | `FALSE` | — |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |
| `school_id` | BIGINT | NO | — | FK → `schools.id` `RESTRICT` (ditambah 000003) |

**Constraints:**
- `chk_academic_years_semester CHECK (semester IN ('ganjil','genap'))`
- `chk_academic_years_tanggal CHECK (tgl_selesai > tgl_mulai)`
- `uq_academic_years UNIQUE(school_id, nama, semester)` ← di-scope per sekolah di 000003

**Index:**
- `uq_academic_years_active UNIQUE(school_id) WHERE is_active` → **partial unique index: hanya satu periode aktif per sekolah**
- `idx_academic_years_school_id (school_id)`

---

### 4.7 `holidays` — Hari libur

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `academic_year_id` | BIGINT | NO | — | FK → `academic_years.id` `CASCADE` |
| `tanggal` | DATE | NO | — | — |
| `keterangan` | VARCHAR(150) | NO | — | — |
| `jenis` | VARCHAR(20) | NO | `'nasional'` | `nasional` \| `cuti_bersama` \| `sekolah` |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `uq_holidays_academic_year_tanggal UNIQUE(academic_year_id, tanggal)`
(diubah dari `UNIQUE(tanggal)` global di 000003), `chk_holidays_jenis`

**Index:** `idx_holidays_academic_year`

---

### 4.8 `classes` — Kelas / rombel

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `academic_year_id` | BIGINT | NO | — | FK → `academic_years.id` `RESTRICT` |
| `wali_kelas_id` | BIGINT | YES | — | FK → `staff.id` `SET NULL` |
| `nama_kelas` | VARCHAR(20) | NO | — | mis. `4A` |
| `tingkat` | SMALLINT | NO | — | 1–6 |
| `is_active` | BOOLEAN | NO | `TRUE` | — |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `chk_classes_tingkat CHECK (tingkat BETWEEN 1 AND 6)`,
`uq_classes_nama UNIQUE(academic_year_id, nama_kelas)`

**Index:** `idx_classes_wali_kelas`

> ⚠️ Catatan: `classes` **tidak** punya `school_id` langsung. Scoping sekolah
> dilakukan lewat join `academic_years.school_id`.

---

### 4.9 `subjects` — Mata pelajaran

| Kolom | Tipe | Null | Default |
|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — |
| `kode` | VARCHAR(20) | NO | — **UNIQUE** |
| `nama` | VARCHAR(100) | NO | — |
| `is_active` | BOOLEAN | NO | `TRUE` |
| `created_at` | TIMESTAMPTZ | NO | `now()` |

---

### 4.10 `class_subjects` — Mapel per kelas + guru pengampu

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `class_id` | BIGINT | NO | — | FK → `classes.id` `CASCADE` |
| `subject_id` | BIGINT | NO | — | FK → `subjects.id` `RESTRICT` |
| `teacher_id` | BIGINT | NO | — | FK → `staff.id` `RESTRICT` |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:**
- `uq_class_subjects UNIQUE(class_id, subject_id)` — satu mapel satu guru per kelas
- `uq_class_subjects_id_class UNIQUE(id, class_id)` — **sengaja dibuat** agar FK
  komposit dari `attendance_sessions` bisa memvalidasi bahwa mapel milik kelas yang sama

**Index:** `idx_class_subjects_teacher`

---

### 4.11 `students` — Data siswa

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `nis` | VARCHAR(20) | YES | — | **UNIQUE** (global — perlu di-scope nanti) |
| `nisn` | VARCHAR(20) | YES | — | **UNIQUE** (global — perlu di-scope nanti) |
| `nama` | VARCHAR(100) | NO | — | — |
| `jenis_kelamin` | CHAR(1) | NO | — | `L` \| `P` |
| `no_hp_ortu` | VARCHAR(20) | YES | — | Format `628xxxxxxxxxx` |
| `is_active` | BOOLEAN | NO | `TRUE` | — |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `chk_students_jk`, `uq_students_nis`, `uq_students_nisn`

> ⚠️ Tidak ada `school_id`. Scoping sekolah via `class_enrollments → classes →
> academic_years.school_id`. Unique key `nis`/`nisn` masih global.

---

### 4.12 `class_enrollments` — Riwayat penempatan siswa di kelas

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `class_id` | BIGINT | NO | — | FK → `classes.id` `RESTRICT` |
| `student_id` | BIGINT | NO | — | FK → `students.id` `RESTRICT` |
| `status` | VARCHAR(15) | NO | `'aktif'` | `aktif` \| `naik_kelas` \| `pindah` \| `lulus` \| `keluar` |
| `tgl_masuk` | DATE | NO | `CURRENT_DATE` | — |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `chk_class_enrollments_status`, `uq_class_enrollments UNIQUE(class_id, student_id)`

**Index:**
- `uq_class_enrollments_active UNIQUE(student_id) WHERE status = 'aktif'`
  → **partial unique index: satu siswa hanya boleh punya satu enrollment aktif**
- `idx_class_enrollments_class`

> 📋 **Prosedur kenaikan kelas:** ubah dulu status enrollment lama menjadi
> `naik_kelas`, baru insert enrollment baru. Kalau tidak, partial unique index
> akan menolak.

---

### 4.13 `qr_sessions` — Sesi QR presensi pegawai

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `created_by` | BIGINT | NO | — | FK → `users.id` `RESTRICT` |
| `token_qr` | VARCHAR(64) | NO | — | **UNIQUE**. Secret sesi; token yang tampil di QR diturunkan dari secret ini (rotasi) |
| `tanggal` | DATE | NO | — | — |
| `tipe_sesi` | VARCHAR(10) | NO | — | `masuk` \| `pulang` |
| `jam_buka` | TIME | NO | — | — |
| `jam_tutup` | TIME | NO | — | — |
| `batas_terlambat` | TIME | YES | — | Hanya relevan untuk sesi `masuk` |
| `rotasi_detik` | INTEGER | NO | `30` | Interval rotasi QR; `0` = QR statis |
| `status` | VARCHAR(10) | NO | `'aktif'` | `aktif` \| `selesai` |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |
| `school_id` | BIGINT | NO | — | FK → `schools.id` `RESTRICT` (ditambah 000006) |

**Constraints:**
- `chk_qr_sessions_tipe CHECK (tipe_sesi IN ('masuk','pulang'))`
- `chk_qr_sessions_status CHECK (status IN ('aktif','selesai'))`
- `chk_qr_sessions_jam CHECK (jam_tutup > jam_buka)`
- `chk_qr_sessions_rotasi CHECK (rotasi_detik >= 0)`
- `uq_qr_sessions_token UNIQUE(token_qr)`
- `uq_qr_sessions_school_tanggal_tipe UNIQUE(school_id, tanggal, tipe_sesi)`
  → satu sesi masuk & satu sesi pulang per sekolah per hari
- `fk_qr_sessions_creator_school FOREIGN KEY (created_by, school_id)
   REFERENCES users(id, school_id)` → **creator wajib dari sekolah yang sama**

**Index:** `idx_qr_sessions_school_tanggal (school_id, tanggal)`

---

### 4.14 `staff_attendances` — Presensi harian pegawai

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `staff_id` | BIGINT | NO | — | FK → `staff.id` `RESTRICT` |
| `masuk_session_id` | BIGINT | YES | — | FK → `qr_sessions.id` `SET NULL` |
| `pulang_session_id` | BIGINT | YES | — | FK → `qr_sessions.id` `SET NULL` |
| `corrected_by` | BIGINT | YES | — | FK → `users.id` `SET NULL`; diisi bila TU mengoreksi manual |
| `tanggal` | DATE | NO | — | — |
| `jam_masuk` | TIMESTAMPTZ | YES | — | — |
| `jam_pulang` | TIMESTAMPTZ | YES | — | — |
| `status` | VARCHAR(10) | NO | — | `hadir` \| `terlambat` \| `izin` \| `sakit` \| `alpa` |
| `metode` | VARCHAR(10) | NO | `'qr'` | `qr` \| `manual` |
| `keterangan` | TEXT | YES | — | — |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `chk_staff_attendances_status`, `chk_staff_attendances_metode`,
`uq_staff_attendances UNIQUE(staff_id, tanggal)` → **satu baris per pegawai per hari**

**Index:** `idx_staff_attendances_tanggal`

> 💡 Status `terlambat` ditentukan dengan membandingkan `jam_masuk` terhadap
> `qr_sessions.batas_terlambat` dari sesi `masuk`.

---

### 4.15 `attendance_sessions` — Sesi absen siswa

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `class_id` | BIGINT | NO | — | FK → `classes.id` `RESTRICT` |
| `class_subject_id` | BIGINT | YES | — | FK komposit → `class_subjects(id, class_id)` `RESTRICT`. `NULL` = absen harian |
| `recorded_by` | BIGINT | NO | — | FK → `staff.id` `RESTRICT` |
| `tanggal` | DATE | NO | — | — |
| `is_locked` | BOOLEAN | NO | `FALSE` | Bila `TRUE`, absen tidak boleh diubah |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:**
- `fk_attendance_sessions_class_subject FOREIGN KEY (class_subject_id, class_id)
   REFERENCES class_subjects(id, class_id)` — integritas referensial komposit

**Index (partial unique — dua mode absen):**
- `uq_attendance_sessions_daily UNIQUE(class_id, tanggal) WHERE class_subject_id IS NULL`
  → absen harian: **satu sesi per kelas per hari**
- `uq_attendance_sessions_subject UNIQUE(class_id, class_subject_id, tanggal) WHERE class_subject_id IS NOT NULL`
  → absen mapel: **satu sesi per kelas+mapel per hari**
- `idx_attendance_sessions_tanggal`

---

### 4.16 `student_attendances` — Baris absen per siswa

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `session_id` | BIGINT | NO | — | FK → `attendance_sessions.id` `CASCADE` |
| `student_id` | BIGINT | NO | — | FK → `students.id` `RESTRICT` |
| `status` | VARCHAR(10) | NO | — | `hadir` \| `sakit` \| `izin` \| `alpa` |
| `keterangan` | TEXT | YES | — | — |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

> ⚠️ Perhatikan: status siswa **tidak punya** `terlambat`, berbeda dari presensi
> pegawai. Ini konsisten dengan constraint dan enum.

**Constraints:** `chk_student_attendances_status`, `uq_student_attendances UNIQUE(session_id, student_id)`

**Index:** `idx_student_attendances_student`

---

### 4.17 `staff_attendance_recaps` — Rekap bulanan pegawai (snapshot)

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `staff_id` | BIGINT | NO | — | FK → `staff.id` `RESTRICT` |
| `verified_by` | BIGINT | YES | — | FK → `users.id` `SET NULL` |
| `bulan` | SMALLINT | NO | — | 1–12 |
| `tahun` | SMALLINT | NO | — | — |
| `total_hari_kerja` | INTEGER | NO | `0` | — |
| `total_hadir` | INTEGER | NO | `0` | — |
| `total_terlambat` | INTEGER | NO | `0` | — |
| `total_izin` | INTEGER | NO | `0` | — |
| `total_sakit` | INTEGER | NO | `0` | — |
| `total_alpa` | INTEGER | NO | `0` | — |
| `persentase_hadir` | NUMERIC(5,2) | NO | `0` | Persen, mis. `95.50` |
| `status_kunci` | VARCHAR(10) | NO | `'draft'` | `draft` \| `dikunci` |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `chk_staff_recaps_bulan`, `chk_staff_recaps_status`,
`chk_staff_recaps_total` (semua total ≥ 0), `uq_staff_recaps UNIQUE(staff_id, bulan, tahun)`

> 📌 Sifat tabel: **snapshot** setelah dikunci TU. Sejak migrasi terbaru
> (`d894988`) rekap siswa dihitung *live* dari attendance log — lihat §7.

---

### 4.18 `student_attendance_recaps` — Rekap bulanan siswa (snapshot)

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `student_id` | BIGINT | NO | — | FK → `students.id` `RESTRICT` |
| `class_id` | BIGINT | NO | — | FK → `classes.id` `RESTRICT` |
| `verified_by` | BIGINT | YES | — | FK → `users.id` `SET NULL` |
| `bulan` | SMALLINT | NO | — | 1–12 |
| `tahun` | SMALLINT | NO | — | — |
| `total_hadir` | INTEGER | NO | `0` | — |
| `total_sakit` | INTEGER | NO | `0` | — |
| `total_izin` | INTEGER | NO | `0` | — |
| `total_alpa` | INTEGER | NO | `0` | — |
| `persentase_hadir` | NUMERIC(5,2) | NO | `0` | — |
| `status_kunci` | VARCHAR(10) | NO | `'draft'` | `draft` \| `dikunci` |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `chk_student_recaps_bulan`, `chk_student_recaps_status`,
`chk_student_recaps_total`, `uq_student_recaps UNIQUE(student_id, class_id, bulan, tahun)`

**Index:** `idx_student_recaps_class (class_id, bulan, tahun)`

---

### 4.19 `violation_types` — Katalog jenis pelanggaran

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `school_id` | BIGINT | NO | `1` | FK → `schools.id` `CASCADE` |
| `kode` | VARCHAR(20) | NO | — | mis. `ATR-01` |
| `nama` | VARCHAR(100) | NO | — | — |
| `kategori` | VARCHAR(20) | NO | — | `atribut` \| `kerapihan` \| `perilaku` \| `lainnya` |
| `poin_default` | INTEGER | NO | `0` | — |
| `is_active` | BOOLEAN | NO | `TRUE` | — |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `chk_violation_types_kategori`, `chk_violation_types_poin (>=0)`,
`uq_violation_types_school_kode UNIQUE(school_id, kode)`

**Index:** `idx_violation_types_school`

**Seed pelanggaran (migrasi 000005, `ON CONFLICT DO NOTHING`):**

| Kode | Nama | Kategori | Poin |
|---|---|---|---|
| ATR-01 | Seragam tidak lengkap | atribut | 3 |
| ATR-02 | Tidak memakai sepatu sesuai ketentuan | atribut | 3 |
| ATR-03 | Tidak memakai atribut/dasi sekolah | atribut | 2 |
| KRP-01 | Rambut tidak rapi | kerapihan | 3 |
| KRP-02 | Kuku panjang / kotor | kerapihan | 2 |
| PRL-01 | Terlambat masuk sekolah | perilaku | 2 |
| PRL-02 | Tidak mengerjakan tugas/PR | perilaku | 5 |
| PRL-03 | Mengganggu ketertiban kelas | perilaku | 5 |
| PRL-04 | Membawa barang terlarang/gadget | perilaku | 15 |
| PRL-05 | Perkelahian / bullying | perilaku | 50 |

> ℹ️ Migrasi 000002 juga men-seed 7 baris pelanggaran awal, tapi tabelnya
> di-`DROP` di 000004 lalu dibuat ulang di 000005 — jadi **seed 000002 tidak
> berlaku lagi**. Yang aktif hanya seed 000005 di atas.

---

### 4.20 `discipline_inspections` — Pemeriksaan kedisiplinan per kelas

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `school_id` | BIGINT | NO | `1` | FK → `schools.id` `CASCADE` |
| `class_id` | BIGINT | NO | — | FK → `classes.id` `RESTRICT` |
| `inspector_id` | BIGINT | NO | — | FK → `staff.id` `RESTRICT` |
| `tanggal` | DATE | NO | — | — |
| `jumlah_diperiksa` | INTEGER | NO | `0` | — |
| `catatan` | TEXT | YES | — | — |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `chk_discipline_inspections_jumlah (>=0)`,
`uq_discipline_inspections UNIQUE(class_id, tanggal)`
→ **satu pemeriksaan per kelas per hari** (sengaja tidak menyertakan `school_id`
karena `class_id` sudah unik per sekolah)

**Index:** `idx_discipline_inspections_school`, `idx_discipline_inspections_tanggal`

---

### 4.21 `student_violations` — Catatan pelanggaran siswa

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `school_id` | BIGINT | NO | `1` | FK → `schools.id` `CASCADE` |
| `inspection_id` | BIGINT | **YES** | — | FK → `discipline_inspections.id` `CASCADE`. **Nullable sejak 000005** |
| `student_id` | BIGINT | NO | — | FK → `students.id` `RESTRICT` |
| `violation_type_id` | BIGINT | NO | — | FK → `violation_types.id` `RESTRICT` |
| `poin` | INTEGER | NO | `0` | **Snapshot** poin saat dicatat — sengaja didenormalisasi agar riwayat tidak berubah bila `poin_default` diedit |
| `keterangan` | TEXT | YES | — | — |
| `tindak_lanjut` | VARCHAR(100) | YES | — | — |
| `tanggal` | DATE | NO | `CURRENT_DATE` | Ditambah di 000005 |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `chk_student_violations_poin (>= 0)`

> ⚠️ **Perubahan penting 000005:**
> - `inspection_id` menjadi **NULLABLE** → pelanggaran bisa dicatat langsung tanpa
>   harus lewat pemeriksaan kelas.
> - Constraint `uq_student_violations UNIQUE(inspection_id, student_id, violation_type_id)`
>   dari 000001 **hilang** karena tabelnya di-`DROP` di 000004 dan dibuat ulang di
>   000005 **tanpa** constraint tersebut. Konsekuensinya: siswa yang sama bisa
>   tercatat dengan jenis pelanggaran yang sama lebih dari sekali (duplikat tidak
>   dicegah di level DB).
> - Ditambah kolom `tanggal` + index-nya.

**Index:** `idx_student_violations_school`, `idx_student_violations_student`,
`idx_student_violations_type`, `idx_student_violations_tanggal`

---

### 4.22 `counseling_records` — Sesi Bimbingan Konseling *(migrasi 000007)*

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `school_id` | BIGINT | NO | `1` | FK → `schools.id` `CASCADE` |
| `student_id` | BIGINT | NO | — | FK → `students.id` `RESTRICT` |
| `counselor_id` | BIGINT | YES | — | FK → `staff.id` `SET NULL` |
| `tanggal` | DATE | NO | `CURRENT_DATE` | — |
| `topik` | VARCHAR(200) | NO | — | — |
| `catatan` | TEXT | YES | — | — |
| `tindak_lanjut` | VARCHAR(200) | YES | — | — |
| `status` | VARCHAR(20) | NO | `'scheduled'` | `scheduled` \| `ongoing` \| `completed` |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `chk_counseling_status`

**Index:** `idx_counseling_records_school`, `_student`, `_tanggal`

**Lifecycle `status`:** `scheduled` → `ongoing` → `completed`

---

### 4.23 `parent_summons` — Surat panggilan orang tua *(migrasi 000007)*

| Kolom | Tipe | Null | Default | Keterangan |
|---|---|---|---|---|
| `id` | BIGINT IDENTITY | NO | — | PK |
| `school_id` | BIGINT | NO | `1` | FK → `schools.id` `CASCADE` |
| `student_id` | BIGINT | NO | — | FK → `students.id` `RESTRICT` |
| `created_by` | BIGINT | YES | — | FK → `staff.id` `SET NULL` |
| `nomor_surat` | VARCHAR(80) | NO | — | Unik per sekolah |
| `tanggal_surat` | DATE | NO | `CURRENT_DATE` | — |
| `jadwal_pertemuan` | TIMESTAMPTZ | NO | — | — |
| `ruangan` | VARCHAR(120) | NO | `'Ruang Bimbingan Konseling (BK)'` | — |
| `alasan` | TEXT | NO | — | — |
| `nama_ortu` | VARCHAR(100) | YES | — | — |
| `no_hp_ortu` | VARCHAR(25) | YES | — | — |
| `status` | VARCHAR(20) | NO | `'draft'` | `draft` \| `sent` \| `completed` |
| `sent_at` | TIMESTAMPTZ | YES | — | Diisi saat status → `sent` |
| `completed_at` | TIMESTAMPTZ | YES | — | Diisi saat status → `completed` |
| `catatan_hasil` | TEXT | YES | — | Hasil pertemuan |
| `created_at` | TIMESTAMPTZ | NO | `now()` | — |

**Constraints:** `chk_parent_summons_status`,
`uq_parent_summons_school_nomor UNIQUE(school_id, nomor_surat)`

**Index:** `idx_parent_summons_school`, `_student`, `_status`

**Lifecycle `status`:** `draft` → `sent` → `completed`

---

## 5. Ringkasan Relasi (FK)

| Dari | Kolom | Ke | ON DELETE |
|---|---|---|---|
| `users` | `school_id` | `schools.id` | RESTRICT |
| `user_roles` | `user_id` | `users.id` | CASCADE |
| `user_roles` | `role_id` | `roles.id` | RESTRICT |
| `staff` | `user_id` | `users.id` | SET NULL |
| `academic_years` | `school_id` | `schools.id` | RESTRICT |
| `holidays` | `academic_year_id` | `academic_years.id` | CASCADE |
| `classes` | `academic_year_id` | `academic_years.id` | RESTRICT |
| `classes` | `wali_kelas_id` | `staff.id` | SET NULL |
| `class_subjects` | `class_id` | `classes.id` | CASCADE |
| `class_subjects` | `subject_id` | `subjects.id` | RESTRICT |
| `class_subjects` | `teacher_id` | `staff.id` | RESTRICT |
| `class_enrollments` | `class_id` | `classes.id` | RESTRICT |
| `class_enrollments` | `student_id` | `students.id` | RESTRICT |
| `qr_sessions` | `created_by` | `users.id` | RESTRICT |
| `qr_sessions` | `school_id` | `schools.id` | RESTRICT |
| `qr_sessions` | `(created_by, school_id)` | `users(id, school_id)` | — (komposit) |
| `staff_attendances` | `staff_id` | `staff.id` | RESTRICT |
| `staff_attendances` | `masuk_session_id` | `qr_sessions.id` | SET NULL |
| `staff_attendances` | `pulang_session_id` | `qr_sessions.id` | SET NULL |
| `staff_attendances` | `corrected_by` | `users.id` | SET NULL |
| `attendance_sessions` | `class_id` | `classes.id` | RESTRICT |
| `attendance_sessions` | `(class_subject_id, class_id)` | `class_subjects(id, class_id)` | RESTRICT |
| `attendance_sessions` | `recorded_by` | `staff.id` | RESTRICT |
| `student_attendances` | `session_id` | `attendance_sessions.id` | CASCADE |
| `student_attendances` | `student_id` | `students.id` | RESTRICT |
| `staff_attendance_recaps` | `staff_id` | `staff.id` | RESTRICT |
| `staff_attendance_recaps` | `verified_by` | `users.id` | SET NULL |
| `student_attendance_recaps` | `student_id` | `students.id` | RESTRICT |
| `student_attendance_recaps` | `class_id` | `classes.id` | RESTRICT |
| `student_attendance_recaps` | `verified_by` | `users.id` | SET NULL |
| `violation_types` | `school_id` | `schools.id` | CASCADE |
| `discipline_inspections` | `school_id` | `schools.id` | CASCADE |
| `discipline_inspections` | `class_id` | `classes.id` | RESTRICT |
| `discipline_inspections` | `inspector_id` | `staff.id` | RESTRICT |
| `student_violations` | `school_id` | `schools.id` | CASCADE |
| `student_violations` | `inspection_id` | `discipline_inspections.id` | CASCADE |
| `student_violations` | `student_id` | `students.id` | RESTRICT |
| `student_violations` | `violation_type_id` | `violation_types.id` | RESTRICT |
| `counseling_records` | `school_id` | `schools.id` | CASCADE |
| `counseling_records` | `student_id` | `students.id` | RESTRICT |
| `counseling_records` | `counselor_id` | `staff.id` | SET NULL |
| `parent_summons` | `school_id` | `schools.id` | CASCADE |
| `parent_summons` | `student_id` | `students.id` | RESTRICT |
| `parent_summons` | `created_by` | `staff.id` | SET NULL |

---

## 6. Inventaris Enum / Domain Nilai

| Tabel | Kolom | Nilai Valid |
|---|---|---|
| `academic_years` | `semester` | `ganjil`, `genap` |
| `holidays` | `jenis` | `nasional`, `cuti_bersama`, `sekolah` |
| `class_enrollments` | `status` | `aktif`, `naik_kelas`, `pindah`, `lulus`, `keluar` |
| `students` | `jenis_kelamin` | `L`, `P` |
| `qr_sessions` | `tipe_sesi` | `masuk`, `pulang` |
| `qr_sessions` | `status` | `aktif`, `selesai` |
| `staff_attendances` | `status` | `hadir`, `terlambat`, `izin`, `sakit`, `alpa` |
| `staff_attendances` | `metode` | `qr`, `manual` |
| `student_attendances` | `status` | `hadir`, `sakit`, `izin`, `alpa` |
| `*_attendance_recaps` | `status_kunci` | `draft`, `dikunci` |
| `violation_types` | `kategori` | `atribut`, `kerapihan`, `perilaku`, `lainnya` |
| `counseling_records` | `status` | `scheduled`, `ongoing`, `completed` |
| `parent_summons` | `status` | `draft`, `sent`, `completed` |
| `roles` | `kode` | `admin`, `tu`, `kesiswaan`, `guru`, `kepala_sekolah` |

> ℹ️ Semua enum diimplementasikan sebagai `VARCHAR` + `CHECK constraint`,
> **bukan** native PostgreSQL `ENUM`. Menambah nilai = migrasi `ALTER CONSTRAINT`.

---

## 7. Catatan Desain Penting

1. **Snapshot vs live.** Tabel `*_attendance_recaps` adalah snapshot yang
   dibekukan setelah `status_kunci = 'dikunci'`. Namun sejak commit `d894988`,
   rekap siswa di endpoint dihitung **live** dari `student_attendances`
   (lihat `db/query/recap.sql`). Jangan menganggap recaps selalu terisi.

2. **Denormalisasi `poin`.** `student_violations.poin` sengaja menyalin
   `violation_types.poin_default` pada saat pencatatan. Mengubah
   `poin_default` **tidak boleh** mengubah riwayat poin.

3. **`is_locked` pada `attendance_sessions`.** Penanda sesi absen sudah final;
   update `student_attendances` harus ditolak di layer service.

4. **Dua mode absen.** Absen harian (`class_subject_id IS NULL`) dan absen per
   mapel dibedakan lewat dua *partial unique index*. Query yang mencari sesi
   **wajib** menyertakan kondisi `class_subject_id IS NULL` atau tidak, kalau
   tidak akan salah ambil sesi.

5. **FK komposit `class_subjects(id, class_id)`.** Ini mencegah absen mapel
   dipasangkan ke kelas yang salah. Ada unique constraint tambahan
   (`uq_class_subjects_id_class UNIQUE(id, class_id)`) yang hanya ada untuk
   mendukung FK ini — bukan duplikasi yang bisa dihapus.

6. **Tabel tanpa `school_id`.** `classes`, `subjects`, `class_subjects`,
   `students`, `class_enrollments`, `attendance_sessions`,
   `student_attendances`, `staff`, `staff_attendances`, dan kedua tabel recaps
   **tidak punya** `school_id`. Scoping dilakukan via join ke
   `academic_years.school_id`. Ini penting: query langsung ke tabel-tabel ini
   rawan kebocoran lintas tenant bila tidak di-join dengan benar.

7. **Unique key global yang belum di-scope.** `students.nis`,
   `students.nisn`, dan `staff.nip` masih global. Bila ada sekolah kedua,
   NIS/NIP yang sama akan ditolak. Perlu migrasi `UNIQUE(school_id, nis)` saat
   modul siswa dibangun ulang.

8. **`DEFAULT 1` pada `school_id`.** Banyak tabel baru (000005, 000007)
   memakai `DEFAULT 1`. Ini **jalan pintas** — kode aplikasi tetap harus
   mengisi `school_id` secara eksplisit dari token. Jangan mengandalkan default.

9. **Tabel yang di-drop.** `violation_types`, `discipline_inspections`,
   `student_violations` di-drop di migrasi 000004 lalu dibuat ulang di 000005
   dengan skema berbeda (ditambah `school_id`, `tanggal`). Riwayat migrasi harus
   dijalankan berurutan; tidak bisa loncat ke 000005.

---

## 8. Cara Regenerasi Dokumen Ini

DDS ini diturunkan dari file migrasi. Bila ada migrasi baru:

```bash
# 1. Lihat migrasi yang ada
ls db/migrations/

# 2. Verifikasi state di DB lokal (opsional, paling akurat)
psql "$DATABASE_URL" -c '\d+ students'
pg_dump --schema-only "$DATABASE_URL" > /tmp/schema.sql

# 3. Regenerasi kode sqlc setelah query berubah
sqlc generate
```

Setelah migrasi baru ditambahkan, perbarui §4 dan §5 di dokumen ini.
