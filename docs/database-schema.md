# Skema Basis Data — `backend-ifter`

Dokumen ini memuat **skema basis data lengkap** untuk aplikasi presensi & kedisiplinan
SD Islam Bakti Asih: struktur tabel, kolom, constraint, indeks, trigger, view, dan
SQL DDL lengkap (hasil `pg_dump --schema-only`) dari database PostgreSQL 16 yang
dijalankan lokal.

| | |
|---|---|
| DBMS | PostgreSQL 16.15 |
| Database / user | `app` / `app` (`postgres://app:app@localhost:5432/app`) |
| Jumlah migrasi | 22 (semua `up`, `dirty = false`) |
| Jumlah tabel | 28 (di luar `schema_migrations`) |
| Jumlah view | 5 |
| Jumlah fungsi trigger | 3 |
| Sumber | `db/migrations/*.up.sql` + hasil `pg_dump --schema-only` |
| Tanggal dump | 2026-12-22 |

---

## 1. Daftar isi

- [1. Daftar isi](#1-daftar-isi)
- [2. Ringkasan tabel per domain](#2-ringkasan-tabel-per-domain)
- [3. Diagram relasi (ERD ringkas)](#3-diagram-relasi-erd-ringkas)
- [4. Detail tabel](#4-detail-tabel)
- [5. View](#5-view)
- [6. Fungsi & trigger](#6-fungsi--trigger)
- [7. Indeks parsial penting](#7-indeks-parsial-penting)
- [8. Multi-tenancy (school scoping)](#8-multi-tenancy-school-scoping)
- [9. SQL DDL lengkap](#9-sql-ddl-lengkap)
- [10. Riwayat migrasi](#10-riwayat-migrasi)
- [11. Data seed (kondisi lokal saat dump)](#11-data-seed-kondisi-lokal-saat-dump)
- [12. Cara memuat ulang skema dari dokumen ini](#12-cara-memuat-ulang-skema-dari-dokumen-ini)

---

## 2. Ringkasan tabel per domain

### Identitas sekolah & akses

| Tabel | Kolom | Keterangan |
|---|---|---|
| [`schools`](#schools) | 6 | Tenant sekolah (NPSN, nama, jenjang, zona waktu). |
| [`users`](#users) | 7 | Akun login; `auth_version` dinaikkan trigger untuk mencabut token. |
| [`roles`](#roles) | 5 | Peran: admin, tu, kesiswaan, guru, kepala_sekolah. |
| [`user_roles`](#user_roles) | 4 | Relasi many-to-many user ↔ role. |
| [`staff`](#staff) | 8 | Profil pegawai; opsional terhubung ke `users`. |
| [`revoked_access_tokens`](#revoked_access_tokens) | 2 | Daftar JWT yang sudah dicabut (logout). |
| [`school_audit_events`](#school_audit_events) | 8 | Jejak audit aksi yang mengubah data sekolah. |

### Master data akademik

| Tabel | Kolom | Keterangan |
|---|---|---|
| [`academic_years`](#academic_years) | 9 | Tahun ajaran + semester; hanya satu yang aktif per sekolah. |
| [`classes`](#classes) | 7 | Kelas per tahun ajaran, opsional punya wali kelas. |
| [`subjects`](#subjects) | 6 | Mata pelajaran (bisa milik sekolah atau bersama). |
| [`class_subjects`](#class_subjects) | 5 | Penugasan guru mapel ke kelas. |
| [`students`](#students) | 9 | Data induk siswa (NIS/NISN unik per sekolah). |
| [`class_enrollments`](#class_enrollments) | 6 | Penempatan siswa di kelas; satu yang aktif per siswa. |
| [`holidays`](#holidays) | 6 | Hari libur per tahun ajaran (nasional/cuti bersama/sekolah). |
| [`summons_counters`](#summons_counters) | 3 | Counter nomor surat panggilan per sekolah & periode. |

### Presensi siswa & rekap

| Tabel | Kolom | Keterangan |
|---|---|---|
| [`attendance_sessions`](#attendance_sessions) | 7 | Sesi presensi harian atau per mapel. |
| [`attendance_session_roster`](#attendance_session_roster) | 2 | Snapshot siswa yang wajib diabsen saat sesi dibuat. |
| [`student_attendances`](#student_attendances) | 7 | Status hadir/sakit/izin/alpa per siswa per sesi. |
| [`student_attendance_recaps`](#student_attendance_recaps) | 16 | Rekap bulanan per siswa; dikunci setelah verifikasi. |

### Dispensasi / izin surat

| Tabel | Kolom | Keterangan |
|---|---|---|
| [`dispensation_requests`](#dispensation_requests) | 19 | Permintaan izin/sakit dengan dokumen (bytea) dan keputusan. |

### Absensi pegawai (QR)

| Tabel | Kolom | Keterangan |
|---|---|---|
| [`qr_sessions`](#qr_sessions) | 12 | Sesi QR masuk/pulang pegawai per hari. |
| [`staff_attendances`](#staff_attendances) | 13 | Kehadiran pegawai (QR atau manual, bisa dikoreksi). |
| [`staff_attendance_recaps`](#staff_attendance_recaps) | 16 | Rekap bulanan kehadiran pegawai. |

### Kedisiplinan

| Tabel | Kolom | Keterangan |
|---|---|---|
| [`discipline_inspections`](#discipline_inspections) | 8 | Inspeksi kedisiplinan per kelas per tanggal. |
| [`violation_types`](#violation_types) | 8 | Katalog jenis pelanggaran beserta poin default. |
| [`student_violations`](#student_violations) | 11 | Pelanggaran siswa (poin, keterangan, tindak lanjut). |
| [`counseling_records`](#counseling_records) | 11 | Catatan konseling/bimbingan siswa. |
| [`parent_summons`](#parent_summons) | 18 | Surat panggilan orang tua. |

---

## 3. Diagram relasi (ERD ringkas)

```mermaid
erDiagram
    schools ||--o{ academic_years : "memiliki"
    schools ||--o{ users : "punya akun"
    schools ||--o{ staff : "punya pegawai"
    schools ||--o{ subjects : "punya mapel"
    schools ||--o{ students : "punya siswa"
    schools ||--o{ violation_types : "punya jenis pelanggaran"
    schools ||--o{ school_audit_events : "mencatat audit"

    users ||--o{ user_roles
    roles ||--o{ user_roles
    users ||--o| staff : "profil pegawai"
    users ||--o{ qr_sessions : "membuat sesi QR"
    users ||--o{ revoked_access_tokens

    academic_years ||--o{ classes : "mengelompokkan"
    academic_years ||--o{ holidays : "punya libur"

    staff ||--o{ classes : "wali_kelas_id"
    classes ||--o{ class_subjects
    subjects ||--o{ class_subjects
    staff ||--o{ class_subjects : "teacher_id"

    students ||--o{ class_enrollments
    classes ||--o{ class_enrollments

    classes ||--o{ attendance_sessions : "sesi presensi"
    class_subjects ||--o{ attendance_sessions : "presensi mapel"
    attendance_sessions ||--o{ attendance_session_roster : "snapshot siswa"
    students ||--o{ attendance_session_roster
    attendance_sessions ||--o{ student_attendances
    students ||--o{ student_attendances
    students ||--o{ student_attendance_recaps : "rekap bulanan"
    classes ||--o{ student_attendance_recaps

    dispensation_requests }o--|| students
    dispensation_requests }o--|| classes
    dispensation_requests }o--|| users : "submitted_by"

    qr_sessions ||--o{ staff_attendances : "masuk/pulang"
    staff ||--o{ staff_attendances
    staff ||--o{ staff_attendance_recaps : "rekap bulanan"

    discipline_inspections }o--|| classes
    discipline_inspections }o--|| staff : "inspector_id"
    discipline_inspections ||--o{ student_violations
    students ||--o{ student_violations
    violation_types ||--o{ student_violations
    students ||--o{ counseling_records
    staff ||--o{ counseling_records : "counselor_id"
    students ||--o{ parent_summons
    staff ||--o{ parent_summons : "created_by"
```

Catatan: `student_violations.incident_class_id`, `attendance_sessions.class_subject_id`, dan
`dispensation_requests.class_id` adalah relasi opsional; `classes` → `staff` lewat
`wali_kelas_id` bersifat `ON DELETE SET NULL`.

---

## 4. Detail tabel

### Identitas sekolah & akses

#### `schools`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `npsn` | character varying(8) NOT NULL |
| `nama` | character varying(120) NOT NULL |
| `jenjang` | character varying(20) NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |
| `time_zone` | text DEFAULT 'Asia/Jakarta'::text NOT NULL |

**Constraint:**

- `chk_schools_npsn` — `CHECK (((npsn)::text ~ '^[0-9]{8}$'::text))`
- `chk_schools_time_zone` — `CHECK (((time_zone <> ''::text) AND (time_zone <> 'Local'::text)))`

**Indeks:**

- `schools_pkey` — `CREATE UNIQUE INDEX schools_pkey ON public.schools USING btree (id)`
- `uq_schools_npsn` — `CREATE UNIQUE INDEX uq_schools_npsn ON public.schools USING btree (npsn)`

#### `users`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `username` | character varying(254) NOT NULL |
| `password_hash` | character varying(255) NOT NULL |
| `is_active` | boolean DEFAULT true NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |
| `school_id` | bigint NOT NULL |
| `auth_version` | bigint DEFAULT 1 NOT NULL |

**Foreign key:**

- `users_school_id_fkey` — `FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE RESTRICT`

**Indeks:**

- `idx_users_school_id` — `CREATE INDEX idx_users_school_id ON public.users USING btree (school_id)`
- `uq_users_id_school` — `CREATE UNIQUE INDEX uq_users_id_school ON public.users USING btree (id, school_id)`
- `uq_users_username` — `CREATE UNIQUE INDEX uq_users_username ON public.users USING btree (username)`
- `users_pkey` — `CREATE UNIQUE INDEX users_pkey ON public.users USING btree (id)`

#### `roles`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `kode` | character varying(30) NOT NULL |
| `nama` | character varying(60) NOT NULL |
| `deskripsi` | text |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |

**Indeks:**

- `roles_pkey` — `CREATE UNIQUE INDEX roles_pkey ON public.roles USING btree (id)`
- `uq_roles_kode` — `CREATE UNIQUE INDEX uq_roles_kode ON public.roles USING btree (kode)`

#### `user_roles`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `user_id` | bigint NOT NULL |
| `role_id` | bigint NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |

**Foreign key:**

- `user_roles_role_id_fkey` — `FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE RESTRICT`
- `user_roles_user_id_fkey` — `FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE`

**Indeks:**

- `idx_user_roles_role_id` — `CREATE INDEX idx_user_roles_role_id ON public.user_roles USING btree (role_id)`
- `uq_user_roles` — `CREATE UNIQUE INDEX uq_user_roles ON public.user_roles USING btree (user_id, role_id)`
- `user_roles_pkey` — `CREATE UNIQUE INDEX user_roles_pkey ON public.user_roles USING btree (id)`

#### `staff`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `user_id` | bigint |
| `nip` | character varying(30) |
| `nama` | character varying(100) NOT NULL |
| `jabatan` | character varying(50) |
| `no_hp` | character varying(20) |
| `is_active` | boolean DEFAULT true NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |

**Foreign key:**

- `staff_user_id_fkey` — `FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL`

**Indeks:**

- `staff_pkey` — `CREATE UNIQUE INDEX staff_pkey ON public.staff USING btree (id)`
- `uq_staff_nip` — `CREATE UNIQUE INDEX uq_staff_nip ON public.staff USING btree (nip)`
- `uq_staff_user_id` — `CREATE UNIQUE INDEX uq_staff_user_id ON public.staff USING btree (user_id)`

#### `revoked_access_tokens`

| Kolom | Definisi |
|---|---|
| `token_id` | uuid NOT NULL |
| `expires_at` | timestamp with time zone NOT NULL |

**Indeks:**

- `idx_revoked_access_tokens_expiry` — `CREATE INDEX idx_revoked_access_tokens_expiry ON public.revoked_access_tokens USING btree (expires_at)`
- `revoked_access_tokens_pkey` — `CREATE UNIQUE INDEX revoked_access_tokens_pkey ON public.revoked_access_tokens USING btree (token_id)`

#### `school_audit_events`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `school_id` | bigint NOT NULL |
| `actor_id` | bigint NOT NULL |
| `action` | text NOT NULL |
| `resource_id` | bigint |
| `request_id` | text NOT NULL |
| `status` | integer |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |

**Constraint:**

- `school_audit_events_status_check` — `CHECK (((status >= 100) AND (status <= 599)))`

**Foreign key:**

- `school_audit_events_school_id_fkey` — `FOREIGN KEY (school_id) REFERENCES schools(id)`

**Indeks:**

- `school_audit_events_pkey` — `CREATE UNIQUE INDEX school_audit_events_pkey ON public.school_audit_events USING btree (id)`
- `school_audit_events_school_page` — `CREATE INDEX school_audit_events_school_page ON public.school_audit_events USING btree (school_id, id DESC)`

### Master data akademik

#### `academic_years`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `nama` | character varying(20) NOT NULL |
| `semester` | character varying(10) NOT NULL |
| `tgl_mulai` | date NOT NULL |
| `tgl_selesai` | date NOT NULL |
| `is_active` | boolean DEFAULT false NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |
| `school_id` | bigint NOT NULL |
| `is_demo` | boolean DEFAULT false NOT NULL |

**Constraint:**

- `chk_academic_years_semester` — `CHECK (((semester)::text = ANY ((ARRAY['ganjil'::character varying, 'genap'::character varying])::text[])))`
- `chk_academic_years_tanggal` — `CHECK ((tgl_selesai > tgl_mulai))`
- `chk_demo_academic_year_inactive` — `CHECK (((NOT is_demo) OR (NOT is_active)))`

**Foreign key:**

- `academic_years_school_id_fkey` — `FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE RESTRICT`

**Indeks:**

- `academic_years_pkey` — `CREATE UNIQUE INDEX academic_years_pkey ON public.academic_years USING btree (id)`
- `idx_academic_years_school_id` — `CREATE INDEX idx_academic_years_school_id ON public.academic_years USING btree (school_id)`
- `uq_academic_years` — `CREATE UNIQUE INDEX uq_academic_years ON public.academic_years USING btree (school_id, nama, semester) WHERE (NOT is_demo)`
- `uq_academic_years_active` — `CREATE UNIQUE INDEX uq_academic_years_active ON public.academic_years USING btree (school_id) WHERE is_active`

#### `classes`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `academic_year_id` | bigint NOT NULL |
| `wali_kelas_id` | bigint |
| `nama_kelas` | character varying(20) NOT NULL |
| `tingkat` | smallint NOT NULL |
| `is_active` | boolean DEFAULT true NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |

**Constraint:**

- `chk_classes_tingkat` — `CHECK (((tingkat >= 1) AND (tingkat <= 12)))`

**Foreign key:**

- `classes_academic_year_id_fkey` — `FOREIGN KEY (academic_year_id) REFERENCES academic_years(id) ON DELETE RESTRICT`
- `classes_wali_kelas_id_fkey` — `FOREIGN KEY (wali_kelas_id) REFERENCES staff(id) ON DELETE SET NULL`

**Indeks:**

- `classes_period_homeroom_unique` — `CREATE UNIQUE INDEX classes_period_homeroom_unique ON public.classes USING btree (academic_year_id, wali_kelas_id) WHERE (wali_kelas_id IS NOT NULL)`
- `classes_pkey` — `CREATE UNIQUE INDEX classes_pkey ON public.classes USING btree (id)`
- `idx_classes_wali_kelas` — `CREATE INDEX idx_classes_wali_kelas ON public.classes USING btree (wali_kelas_id)`
- `uq_classes_nama` — `CREATE UNIQUE INDEX uq_classes_nama ON public.classes USING btree (academic_year_id, nama_kelas)`

#### `subjects`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `kode` | character varying(20) NOT NULL |
| `nama` | character varying(100) NOT NULL |
| `is_active` | boolean DEFAULT true NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |
| `school_id` | bigint |

**Foreign key:**

- `subjects_school_id_fkey` — `FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE`

**Indeks:**

- `subjects_pkey` — `CREATE UNIQUE INDEX subjects_pkey ON public.subjects USING btree (id)`
- `uq_subjects_school_kode` — `CREATE UNIQUE INDEX uq_subjects_school_kode ON public.subjects USING btree (school_id, kode)`
- `uq_subjects_shared_kode` — `CREATE UNIQUE INDEX uq_subjects_shared_kode ON public.subjects USING btree (kode) WHERE (school_id IS NULL)`

#### `class_subjects`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `class_id` | bigint NOT NULL |
| `subject_id` | bigint NOT NULL |
| `teacher_id` | bigint NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |

**Foreign key:**

- `class_subjects_class_id_fkey` — `FOREIGN KEY (class_id) REFERENCES classes(id) ON DELETE CASCADE`
- `class_subjects_subject_id_fkey` — `FOREIGN KEY (subject_id) REFERENCES subjects(id) ON DELETE RESTRICT`
- `class_subjects_teacher_id_fkey` — `FOREIGN KEY (teacher_id) REFERENCES staff(id) ON DELETE RESTRICT`

**Indeks:**

- `class_subjects_pkey` — `CREATE UNIQUE INDEX class_subjects_pkey ON public.class_subjects USING btree (id)`
- `idx_class_subjects_teacher` — `CREATE INDEX idx_class_subjects_teacher ON public.class_subjects USING btree (teacher_id)`
- `uq_class_subjects` — `CREATE UNIQUE INDEX uq_class_subjects ON public.class_subjects USING btree (class_id, subject_id)`
- `uq_class_subjects_id_class` — `CREATE UNIQUE INDEX uq_class_subjects_id_class ON public.class_subjects USING btree (id, class_id)`

#### `students`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `nis` | character varying(20) |
| `nisn` | character varying(20) |
| `nama` | character varying(100) NOT NULL |
| `jenis_kelamin` | character(1) NOT NULL |
| `no_hp_ortu` | character varying(20) |
| `is_active` | boolean DEFAULT true NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |
| `school_id` | bigint |

**Constraint:**

- `chk_students_jk` — `CHECK ((jenis_kelamin = ANY (ARRAY['L'::bpchar, 'P'::bpchar])))`

**Foreign key:**

- `students_school_id_fkey` — `FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE RESTRICT`

**Indeks:**

- `students_pkey` — `CREATE UNIQUE INDEX students_pkey ON public.students USING btree (id)`
- `uq_students_school_nis` — `CREATE UNIQUE INDEX uq_students_school_nis ON public.students USING btree (school_id, nis)`
- `uq_students_school_nisn` — `CREATE UNIQUE INDEX uq_students_school_nisn ON public.students USING btree (school_id, nisn)`

#### `class_enrollments`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `class_id` | bigint NOT NULL |
| `student_id` | bigint NOT NULL |
| `status` | character varying(15) DEFAULT 'aktif'::character varying NOT NULL |
| `tgl_masuk` | date DEFAULT CURRENT_DATE NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |

**Constraint:**

- `chk_class_enrollments_status` — `CHECK (((status)::text = ANY ((ARRAY['aktif'::character varying, 'naik_kelas'::character varying, 'pindah'::character varying, 'lulus'::character varying, 'keluar'::character varying])::text[])))`

**Foreign key:**

- `class_enrollments_class_id_fkey` — `FOREIGN KEY (class_id) REFERENCES classes(id) ON DELETE RESTRICT`
- `class_enrollments_student_id_fkey` — `FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE RESTRICT`

**Indeks:**

- `class_enrollments_pkey` — `CREATE UNIQUE INDEX class_enrollments_pkey ON public.class_enrollments USING btree (id)`
- `idx_class_enrollments_class` — `CREATE INDEX idx_class_enrollments_class ON public.class_enrollments USING btree (class_id)`
- `uq_class_enrollments` — `CREATE UNIQUE INDEX uq_class_enrollments ON public.class_enrollments USING btree (class_id, student_id)`
- `uq_class_enrollments_active` — `CREATE UNIQUE INDEX uq_class_enrollments_active ON public.class_enrollments USING btree (student_id) WHERE ((status)::text = 'aktif'::text)`

#### `holidays`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `academic_year_id` | bigint NOT NULL |
| `tanggal` | date NOT NULL |
| `keterangan` | character varying(150) NOT NULL |
| `jenis` | character varying(20) DEFAULT 'nasional'::character varying NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |

**Constraint:**

- `chk_holidays_jenis` — `CHECK (((jenis)::text = ANY ((ARRAY['nasional'::character varying, 'cuti_bersama'::character varying, 'sekolah'::character varying])::text[])))`

**Foreign key:**

- `holidays_academic_year_id_fkey` — `FOREIGN KEY (academic_year_id) REFERENCES academic_years(id) ON DELETE CASCADE`

**Indeks:**

- `holidays_pkey` — `CREATE UNIQUE INDEX holidays_pkey ON public.holidays USING btree (id)`
- `idx_holidays_academic_year` — `CREATE INDEX idx_holidays_academic_year ON public.holidays USING btree (academic_year_id)`
- `uq_holidays_academic_year_tanggal` — `CREATE UNIQUE INDEX uq_holidays_academic_year_tanggal ON public.holidays USING btree (academic_year_id, tanggal)`

#### `summons_counters`

| Kolom | Definisi |
|---|---|
| `school_id` | bigint NOT NULL |
| `period` | date NOT NULL |
| `last_number` | bigint NOT NULL |

**Foreign key:**

- `summons_counters_school_id_fkey` — `FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE`

**Indeks:**

- `summons_counters_pkey` — `CREATE UNIQUE INDEX summons_counters_pkey ON public.summons_counters USING btree (school_id, period)`

### Presensi siswa & rekap

#### `attendance_sessions`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `class_id` | bigint NOT NULL |
| `class_subject_id` | bigint |
| `recorded_by` | bigint NOT NULL |
| `tanggal` | date NOT NULL |
| `is_locked` | boolean DEFAULT false NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |

**Foreign key:**

- `attendance_sessions_class_id_fkey` — `FOREIGN KEY (class_id) REFERENCES classes(id) ON DELETE RESTRICT`
- `attendance_sessions_recorded_by_fkey` — `FOREIGN KEY (recorded_by) REFERENCES staff(id) ON DELETE RESTRICT`
- `fk_attendance_sessions_class_subject` — `FOREIGN KEY (class_subject_id, class_id) REFERENCES class_subjects(id, class_id) ON DELETE RESTRICT`

**Indeks:**

- `attendance_sessions_pkey` — `CREATE UNIQUE INDEX attendance_sessions_pkey ON public.attendance_sessions USING btree (id)`
- `idx_attendance_sessions_tanggal` — `CREATE INDEX idx_attendance_sessions_tanggal ON public.attendance_sessions USING btree (tanggal)`
- `uq_attendance_sessions_daily` — `CREATE UNIQUE INDEX uq_attendance_sessions_daily ON public.attendance_sessions USING btree (class_id, tanggal) WHERE (class_subject_id IS NULL)`
- `uq_attendance_sessions_subject` — `CREATE UNIQUE INDEX uq_attendance_sessions_subject ON public.attendance_sessions USING btree (class_id, class_subject_id, tanggal) WHERE (class_subject_id IS NOT NULL)`

#### `attendance_session_roster`

| Kolom | Definisi |
|---|---|
| `session_id` | bigint NOT NULL |
| `student_id` | bigint NOT NULL |

**Foreign key:**

- `attendance_session_roster_session_id_fkey` — `FOREIGN KEY (session_id) REFERENCES attendance_sessions(id) ON DELETE CASCADE`
- `attendance_session_roster_student_id_fkey` — `FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE RESTRICT`

**Indeks:**

- `attendance_session_roster_pkey` — `CREATE UNIQUE INDEX attendance_session_roster_pkey ON public.attendance_session_roster USING btree (session_id, student_id)`

#### `student_attendances`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `session_id` | bigint NOT NULL |
| `student_id` | bigint NOT NULL |
| `status` | character varying(10) NOT NULL |
| `keterangan` | text |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |
| `revision` | bigint DEFAULT 1 NOT NULL |

**Constraint:**

- `chk_student_attendances_status` — `CHECK (((status)::text = ANY ((ARRAY['hadir'::character varying, 'sakit'::character varying, 'izin'::character varying, 'alpa'::character varying])::text[])))`
- `student_attendances_revision_check` — `CHECK ((revision > 0))`

**Foreign key:**

- `fk_student_attendances_roster` — `FOREIGN KEY (session_id, student_id) REFERENCES attendance_session_roster(session_id, student_id)`
- `student_attendances_session_id_fkey` — `FOREIGN KEY (session_id) REFERENCES attendance_sessions(id) ON DELETE CASCADE`
- `student_attendances_student_id_fkey` — `FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE RESTRICT`

**Indeks:**

- `idx_student_attendances_student` — `CREATE INDEX idx_student_attendances_student ON public.student_attendances USING btree (student_id)`
- `student_attendances_pkey` — `CREATE UNIQUE INDEX student_attendances_pkey ON public.student_attendances USING btree (id)`
- `uq_student_attendances` — `CREATE UNIQUE INDEX uq_student_attendances ON public.student_attendances USING btree (session_id, student_id)`

#### `student_attendance_recaps`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `student_id` | bigint NOT NULL |
| `class_id` | bigint NOT NULL |
| `verified_by` | bigint |
| `bulan` | smallint NOT NULL |
| `tahun` | smallint NOT NULL |
| `total_hadir` | integer DEFAULT 0 NOT NULL |
| `total_sakit` | integer DEFAULT 0 NOT NULL |
| `total_izin` | integer DEFAULT 0 NOT NULL |
| `total_alpa` | integer DEFAULT 0 NOT NULL |
| `persentase_hadir` | numeric(5,2) DEFAULT 0 NOT NULL |
| `status_kunci` | character varying(10) DEFAULT 'draft'::character varying NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |
| `total_dijadwalkan` | integer DEFAULT 0 NOT NULL |
| `total_belum_tercatat` | integer DEFAULT 0 NOT NULL |
| `source_revision` | text |

**Constraint:**

- `chk_student_recaps_bulan` — `CHECK (((bulan >= 1) AND (bulan <= 12)))`
- `chk_student_recaps_status` — `CHECK (((status_kunci)::text = ANY ((ARRAY['draft'::character varying, 'dikunci'::character varying])::text[])))`
- `chk_student_recaps_total` — `CHECK (((total_hadir >= 0) AND (total_sakit >= 0) AND (total_izin >= 0) AND (total_alpa >= 0)))`

**Foreign key:**

- `student_attendance_recaps_class_id_fkey` — `FOREIGN KEY (class_id) REFERENCES classes(id) ON DELETE RESTRICT`
- `student_attendance_recaps_student_id_fkey` — `FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE RESTRICT`
- `student_attendance_recaps_verified_by_fkey` — `FOREIGN KEY (verified_by) REFERENCES users(id) ON DELETE SET NULL`

**Indeks:**

- `idx_student_recaps_class` — `CREATE INDEX idx_student_recaps_class ON public.student_attendance_recaps USING btree (class_id, bulan, tahun)`
- `idx_student_recaps_locked_class_period` — `CREATE INDEX idx_student_recaps_locked_class_period ON public.student_attendance_recaps USING btree (class_id, tahun, bulan) WHERE ((status_kunci)::text = 'dikunci'::text)`
- `student_attendance_recaps_pkey` — `CREATE UNIQUE INDEX student_attendance_recaps_pkey ON public.student_attendance_recaps USING btree (id)`
- `uq_student_recaps` — `CREATE UNIQUE INDEX uq_student_recaps ON public.student_attendance_recaps USING btree (student_id, class_id, bulan, tahun)`

### Dispensasi / izin surat

#### `dispensation_requests`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `school_id` | bigint NOT NULL |
| `class_id` | bigint NOT NULL |
| `student_id` | bigint NOT NULL |
| `submitted_by` | bigint NOT NULL |
| `request_id` | uuid NOT NULL |
| `category` | character varying(5) NOT NULL |
| `starts_on` | date NOT NULL |
| `ends_on` | date NOT NULL |
| `note` | character varying(1000) DEFAULT ''::character varying NOT NULL |
| `filename` | character varying(255) NOT NULL |
| `mime_type` | character varying(30) NOT NULL |
| `document_hash` | character varying(64) NOT NULL |
| `document` | bytea NOT NULL |
| `status` | character varying(8) DEFAULT 'pending'::character varying NOT NULL |
| `decided_by` | bigint |
| `decided_at` | timestamp with time zone |
| `decision_reason` | character varying(1000) |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |

**Constraint:**

- `dispensation_requests_category_check` — `CHECK (((category)::text = ANY ((ARRAY['izin'::character varying, 'sakit'::character varying])::text[])))`
- `dispensation_requests_check` — `CHECK ((ends_on >= starts_on))`
- `dispensation_requests_check1` — `CHECK (((((status)::text = 'pending'::text) AND (decided_by IS NULL) AND (decided_at IS NULL) AND (decision_reason IS NULL)) OR (((status)::text = ANY ((ARRAY['approved'::character varying, 'rejected'::character varying])::text[])) AND (decided_by IS NOT NULL) AND (decided_at IS NOT NULL))))`
- `dispensation_requests_check2` — `CHECK ((((status)::text <> 'rejected'::text) OR (NULLIF(btrim((COALESCE(decision_reason, ''::character varying))::text), ''::text) IS NOT NULL)))`
- `dispensation_requests_document_check` — `CHECK (((octet_length(document) >= 1) AND (octet_length(document) <= 5242880)))`
- `dispensation_requests_mime_type_check` — `CHECK (((mime_type)::text = ANY ((ARRAY['application/pdf'::character varying, 'image/jpeg'::character varying, 'image/png'::character varying])::text[])))`
- `dispensation_requests_status_check` — `CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'approved'::character varying, 'rejected'::character varying])::text[])))`

**Foreign key:**

- `dispensation_requests_class_id_fkey` — `FOREIGN KEY (class_id) REFERENCES classes(id)`
- `dispensation_requests_decided_by_school_id_fkey` — `FOREIGN KEY (decided_by, school_id) REFERENCES users(id, school_id)`
- `dispensation_requests_school_id_fkey` — `FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE RESTRICT`
- `dispensation_requests_student_id_fkey` — `FOREIGN KEY (student_id) REFERENCES students(id)`
- `dispensation_requests_submitted_by_school_id_fkey` — `FOREIGN KEY (submitted_by, school_id) REFERENCES users(id, school_id)`

**Indeks:**

- `dispensation_requests_pkey` — `CREATE UNIQUE INDEX dispensation_requests_pkey ON public.dispensation_requests USING btree (id)`
- `dispensation_requests_school_id_submitted_by_request_id_key` — `CREATE UNIQUE INDEX dispensation_requests_school_id_submitted_by_request_id_key ON public.dispensation_requests USING btree (school_id, submitted_by, request_id)`
- `idx_dispensations_school_status` — `CREATE INDEX idx_dispensations_school_status ON public.dispensation_requests USING btree (school_id, status, id DESC)`
- `idx_dispensations_school_student` — `CREATE INDEX idx_dispensations_school_student ON public.dispensation_requests USING btree (school_id, student_id, starts_on, ends_on)`

### Absensi pegawai (QR)

#### `qr_sessions`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `created_by` | bigint NOT NULL |
| `token_qr` | character varying(64) NOT NULL |
| `tanggal` | date NOT NULL |
| `tipe_sesi` | character varying(10) NOT NULL |
| `jam_buka` | time without time zone NOT NULL |
| `jam_tutup` | time without time zone NOT NULL |
| `batas_terlambat` | time without time zone |
| `rotasi_detik` | integer DEFAULT 30 NOT NULL |
| `status` | character varying(10) DEFAULT 'aktif'::character varying NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |
| `school_id` | bigint NOT NULL |

**Constraint:**

- `chk_qr_sessions_jam` — `CHECK ((jam_tutup > jam_buka))`
- `chk_qr_sessions_rotasi` — `CHECK ((rotasi_detik >= 0))`
- `chk_qr_sessions_status` — `CHECK (((status)::text = ANY ((ARRAY['aktif'::character varying, 'selesai'::character varying])::text[])))`
- `chk_qr_sessions_tipe` — `CHECK (((tipe_sesi)::text = ANY ((ARRAY['masuk'::character varying, 'pulang'::character varying])::text[])))`

**Foreign key:**

- `fk_qr_sessions_creator_school` — `FOREIGN KEY (created_by, school_id) REFERENCES users(id, school_id)`
- `qr_sessions_created_by_fkey` — `FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE RESTRICT`
- `qr_sessions_school_id_fkey` — `FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE RESTRICT`

**Indeks:**

- `idx_qr_sessions_school_tanggal` — `CREATE INDEX idx_qr_sessions_school_tanggal ON public.qr_sessions USING btree (school_id, tanggal)`
- `qr_sessions_pkey` — `CREATE UNIQUE INDEX qr_sessions_pkey ON public.qr_sessions USING btree (id)`
- `uq_qr_sessions_school_tanggal_tipe` — `CREATE UNIQUE INDEX uq_qr_sessions_school_tanggal_tipe ON public.qr_sessions USING btree (school_id, tanggal, tipe_sesi)`
- `uq_qr_sessions_token` — `CREATE UNIQUE INDEX uq_qr_sessions_token ON public.qr_sessions USING btree (token_qr)`

#### `staff_attendances`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `staff_id` | bigint NOT NULL |
| `masuk_session_id` | bigint |
| `pulang_session_id` | bigint |
| `corrected_by` | bigint |
| `tanggal` | date NOT NULL |
| `jam_masuk` | timestamp with time zone |
| `jam_pulang` | timestamp with time zone |
| `status` | character varying(10) NOT NULL |
| `metode` | character varying(10) DEFAULT 'qr'::character varying NOT NULL |
| `keterangan` | text |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |
| `revision` | bigint DEFAULT 1 NOT NULL |

**Constraint:**

- `chk_staff_attendances_metode` — `CHECK (((metode)::text = ANY ((ARRAY['qr'::character varying, 'manual'::character varying])::text[])))`
- `chk_staff_attendances_status` — `CHECK (((status)::text = ANY ((ARRAY['hadir'::character varying, 'terlambat'::character varying, 'izin'::character varying, 'sakit'::character varying, 'alpa'::character varying])::text[])))`
- `staff_attendances_revision_check` — `CHECK ((revision > 0))`

**Foreign key:**

- `staff_attendances_corrected_by_fkey` — `FOREIGN KEY (corrected_by) REFERENCES users(id) ON DELETE SET NULL`
- `staff_attendances_masuk_session_id_fkey` — `FOREIGN KEY (masuk_session_id) REFERENCES qr_sessions(id) ON DELETE SET NULL`
- `staff_attendances_pulang_session_id_fkey` — `FOREIGN KEY (pulang_session_id) REFERENCES qr_sessions(id) ON DELETE SET NULL`
- `staff_attendances_staff_id_fkey` — `FOREIGN KEY (staff_id) REFERENCES staff(id) ON DELETE RESTRICT`

**Indeks:**

- `idx_staff_attendances_tanggal` — `CREATE INDEX idx_staff_attendances_tanggal ON public.staff_attendances USING btree (tanggal)`
- `staff_attendances_pkey` — `CREATE UNIQUE INDEX staff_attendances_pkey ON public.staff_attendances USING btree (id)`
- `uq_staff_attendances` — `CREATE UNIQUE INDEX uq_staff_attendances ON public.staff_attendances USING btree (staff_id, tanggal)`

#### `staff_attendance_recaps`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `staff_id` | bigint NOT NULL |
| `verified_by` | bigint |
| `bulan` | smallint NOT NULL |
| `tahun` | smallint NOT NULL |
| `total_hari_kerja` | integer DEFAULT 0 NOT NULL |
| `total_hadir` | integer DEFAULT 0 NOT NULL |
| `total_terlambat` | integer DEFAULT 0 NOT NULL |
| `total_izin` | integer DEFAULT 0 NOT NULL |
| `total_sakit` | integer DEFAULT 0 NOT NULL |
| `total_alpa` | integer DEFAULT 0 NOT NULL |
| `persentase_hadir` | numeric(5,2) DEFAULT 0 NOT NULL |
| `status_kunci` | character varying(10) DEFAULT 'draft'::character varying NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |
| `total_belum_tercatat` | integer DEFAULT 0 NOT NULL |
| `source_revision` | text |

**Constraint:**

- `chk_staff_recaps_bulan` — `CHECK (((bulan >= 1) AND (bulan <= 12)))`
- `chk_staff_recaps_status` — `CHECK (((status_kunci)::text = ANY ((ARRAY['draft'::character varying, 'dikunci'::character varying])::text[])))`
- `chk_staff_recaps_total` — `CHECK (((total_hari_kerja >= 0) AND (total_hadir >= 0) AND (total_terlambat >= 0) AND (total_izin >= 0) AND (total_sakit >= 0) AND (total_alpa >= 0)))`

**Foreign key:**

- `staff_attendance_recaps_staff_id_fkey` — `FOREIGN KEY (staff_id) REFERENCES staff(id) ON DELETE RESTRICT`
- `staff_attendance_recaps_verified_by_fkey` — `FOREIGN KEY (verified_by) REFERENCES users(id) ON DELETE SET NULL`

**Indeks:**

- `staff_attendance_recaps_pkey` — `CREATE UNIQUE INDEX staff_attendance_recaps_pkey ON public.staff_attendance_recaps USING btree (id)`
- `uq_staff_recaps` — `CREATE UNIQUE INDEX uq_staff_recaps ON public.staff_attendance_recaps USING btree (staff_id, bulan, tahun)`

### Kedisiplinan

#### `discipline_inspections`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `school_id` | bigint DEFAULT 1 NOT NULL |
| `class_id` | bigint NOT NULL |
| `inspector_id` | bigint NOT NULL |
| `tanggal` | date NOT NULL |
| `jumlah_diperiksa` | integer DEFAULT 0 NOT NULL |
| `catatan` | text |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |

**Constraint:**

- `chk_discipline_inspections_jumlah` — `CHECK ((jumlah_diperiksa >= 0))`

**Foreign key:**

- `discipline_inspections_class_id_fkey` — `FOREIGN KEY (class_id) REFERENCES classes(id) ON DELETE RESTRICT`
- `discipline_inspections_inspector_id_fkey` — `FOREIGN KEY (inspector_id) REFERENCES staff(id) ON DELETE RESTRICT`
- `discipline_inspections_school_id_fkey` — `FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE`

**Indeks:**

- `discipline_inspections_pkey` — `CREATE UNIQUE INDEX discipline_inspections_pkey ON public.discipline_inspections USING btree (id)`
- `idx_discipline_inspections_school` — `CREATE INDEX idx_discipline_inspections_school ON public.discipline_inspections USING btree (school_id)`
- `idx_discipline_inspections_tanggal` — `CREATE INDEX idx_discipline_inspections_tanggal ON public.discipline_inspections USING btree (tanggal)`
- `uq_discipline_inspections` — `CREATE UNIQUE INDEX uq_discipline_inspections ON public.discipline_inspections USING btree (class_id, tanggal)`
- `uq_discipline_inspections_id_school` — `CREATE UNIQUE INDEX uq_discipline_inspections_id_school ON public.discipline_inspections USING btree (id, school_id)`

#### `violation_types`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `school_id` | bigint DEFAULT 1 NOT NULL |
| `kode` | character varying(20) NOT NULL |
| `nama` | character varying(100) NOT NULL |
| `kategori` | character varying(20) NOT NULL |
| `poin_default` | integer DEFAULT 0 NOT NULL |
| `is_active` | boolean DEFAULT true NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |

**Constraint:**

- `chk_violation_types_kategori` — `CHECK (((kategori)::text = ANY ((ARRAY['atribut'::character varying, 'kerapihan'::character varying, 'perilaku'::character varying, 'lainnya'::character varying])::text[])))`
- `chk_violation_types_poin` — `CHECK ((poin_default >= 0))`

**Foreign key:**

- `violation_types_school_id_fkey` — `FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE`

**Indeks:**

- `idx_violation_types_school` — `CREATE INDEX idx_violation_types_school ON public.violation_types USING btree (school_id)`
- `uq_violation_types_id_school` — `CREATE UNIQUE INDEX uq_violation_types_id_school ON public.violation_types USING btree (id, school_id)`
- `uq_violation_types_school_kode` — `CREATE UNIQUE INDEX uq_violation_types_school_kode ON public.violation_types USING btree (school_id, kode)`
- `violation_types_pkey` — `CREATE UNIQUE INDEX violation_types_pkey ON public.violation_types USING btree (id)`

#### `student_violations`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `school_id` | bigint DEFAULT 1 NOT NULL |
| `inspection_id` | bigint |
| `student_id` | bigint NOT NULL |
| `violation_type_id` | bigint NOT NULL |
| `poin` | integer DEFAULT 0 NOT NULL |
| `keterangan` | text |
| `tindak_lanjut` | character varying(100) |
| `tanggal` | date DEFAULT CURRENT_DATE NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |
| `incident_class_id` | bigint |

**Constraint:**

- `chk_student_violations_poin` — `CHECK ((poin >= 0))`

**Foreign key:**

- `fk_student_violations_inspection_school` — `FOREIGN KEY (inspection_id, school_id) REFERENCES discipline_inspections(id, school_id) ON DELETE CASCADE NOT VALID`
- `fk_student_violations_type_school` — `FOREIGN KEY (violation_type_id, school_id) REFERENCES violation_types(id, school_id) ON DELETE RESTRICT NOT VALID`
- `student_violations_incident_class_id_fkey` — `FOREIGN KEY (incident_class_id) REFERENCES classes(id) ON DELETE RESTRICT`
- `student_violations_school_id_fkey` — `FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE`
- `student_violations_student_id_fkey` — `FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE RESTRICT`
- `student_violations_violation_type_id_fkey` — `FOREIGN KEY (violation_type_id) REFERENCES violation_types(id) ON DELETE RESTRICT`

**Indeks:**

- `idx_student_violations_school` — `CREATE INDEX idx_student_violations_school ON public.student_violations USING btree (school_id)`
- `idx_student_violations_student` — `CREATE INDEX idx_student_violations_student ON public.student_violations USING btree (student_id)`
- `idx_student_violations_tanggal` — `CREATE INDEX idx_student_violations_tanggal ON public.student_violations USING btree (tanggal)`
- `idx_student_violations_type` — `CREATE INDEX idx_student_violations_type ON public.student_violations USING btree (violation_type_id)`
- `student_violations_pkey` — `CREATE UNIQUE INDEX student_violations_pkey ON public.student_violations USING btree (id)`

#### `counseling_records`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `school_id` | bigint DEFAULT 1 NOT NULL |
| `student_id` | bigint NOT NULL |
| `counselor_id` | bigint |
| `tanggal` | date DEFAULT CURRENT_DATE NOT NULL |
| `topik` | character varying(200) NOT NULL |
| `catatan` | text |
| `tindak_lanjut` | character varying(200) |
| `status` | character varying(20) DEFAULT 'scheduled'::character varying NOT NULL |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |
| `revision` | bigint DEFAULT 1 NOT NULL |

**Constraint:**

- `chk_counseling_status` — `CHECK (((status)::text = ANY ((ARRAY['scheduled'::character varying, 'ongoing'::character varying, 'completed'::character varying])::text[])))`
- `counseling_records_revision_check` — `CHECK ((revision > 0))`

**Foreign key:**

- `counseling_records_counselor_id_fkey` — `FOREIGN KEY (counselor_id) REFERENCES staff(id) ON DELETE SET NULL`
- `counseling_records_school_id_fkey` — `FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE`
- `counseling_records_student_id_fkey` — `FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE RESTRICT`

**Indeks:**

- `counseling_records_pkey` — `CREATE UNIQUE INDEX counseling_records_pkey ON public.counseling_records USING btree (id)`
- `idx_counseling_records_school` — `CREATE INDEX idx_counseling_records_school ON public.counseling_records USING btree (school_id)`
- `idx_counseling_records_student` — `CREATE INDEX idx_counseling_records_student ON public.counseling_records USING btree (student_id)`
- `idx_counseling_records_tanggal` — `CREATE INDEX idx_counseling_records_tanggal ON public.counseling_records USING btree (tanggal)`

#### `parent_summons`

| Kolom | Definisi |
|---|---|
| `id` | bigint NOT NULL |
| `school_id` | bigint DEFAULT 1 NOT NULL |
| `student_id` | bigint NOT NULL |
| `created_by` | bigint |
| `nomor_surat` | character varying(80) NOT NULL |
| `tanggal_surat` | date DEFAULT CURRENT_DATE NOT NULL |
| `jadwal_pertemuan` | timestamp with time zone NOT NULL |
| `ruangan` | character varying(120) DEFAULT 'Ruang Bimbingan Konseling (BK)'::character varying NOT NULL |
| `alasan` | text NOT NULL |
| `nama_ortu` | character varying(100) |
| `no_hp_ortu` | character varying(25) |
| `status` | character varying(20) DEFAULT 'draft'::character varying NOT NULL |
| `sent_at` | timestamp with time zone |
| `completed_at` | timestamp with time zone |
| `catatan_hasil` | text |
| `created_at` | timestamp with time zone DEFAULT now() NOT NULL |
| `request_key` | character varying(36) |
| `request_hash` | text |

**Constraint:**

- `chk_parent_summons_status` — `CHECK (((status)::text = ANY ((ARRAY['draft'::character varying, 'sent'::character varying, 'completed'::character varying])::text[])))`

**Foreign key:**

- `parent_summons_created_by_fkey` — `FOREIGN KEY (created_by) REFERENCES staff(id) ON DELETE SET NULL`
- `parent_summons_school_id_fkey` — `FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE`
- `parent_summons_student_id_fkey` — `FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE RESTRICT`

**Indeks:**

- `idx_parent_summons_school` — `CREATE INDEX idx_parent_summons_school ON public.parent_summons USING btree (school_id)`
- `idx_parent_summons_status` — `CREATE INDEX idx_parent_summons_status ON public.parent_summons USING btree (status)`
- `idx_parent_summons_student` — `CREATE INDEX idx_parent_summons_student ON public.parent_summons USING btree (student_id)`
- `parent_summons_pkey` — `CREATE UNIQUE INDEX parent_summons_pkey ON public.parent_summons USING btree (id)`
- `uq_parent_summons_school_nomor` — `CREATE UNIQUE INDEX uq_parent_summons_school_nomor ON public.parent_summons USING btree (school_id, nomor_surat)`
- `uq_summons_school_request` — `CREATE UNIQUE INDEX uq_summons_school_request ON public.parent_summons USING btree (school_id, request_key)`

---

## 5. View

Lima view dipakai untuk membaca data lintas tabel secara aman (tanpa join manual di kode aplikasi):

| View | Fungsi |
|---|---|
| `student_recap_daily_source` | Satu baris per siswa per sesi presensi harian; `status` hanya terisi bila sesi sudah dikunci. |
| `student_recap_source_totals` | Agregasi bulanan dari `student_recap_daily_source` + hash `source_revision` untuk deteksi perubahan. |
| `discipline_school_students` | Pemetaan `student_id → school_id` dari `class_enrollments → classes → academic_years`. |
| `discipline_scoped_violations` | `student_violations` yang sudah divalidasi lintas sekolah, tipe pelanggaran, dan inspeksi. |
| `dispensation_metadata` | Metadata permintaan dispensasi tanpa kolom `document` (bytea); menyertakan `document_size`. |

### `student_recap_daily_source`

```sql
--
-- Name: student_recap_daily_source; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.student_recap_daily_source AS
 SELECT ay.school_id,
    s.class_id,
    r.student_id,
    s.id AS session_id,
    s.tanggal,
        CASE
            WHEN s.is_locked THEN a.status
            ELSE NULL::character varying
        END AS status,
        CASE
            WHEN s.is_locked THEN a.keterangan
            ELSE NULL::text
        END AS keterangan,
    s.is_locked,
    COALESCE(a.revision, (0)::bigint) AS attendance_revision
   FROM ((((public.attendance_sessions s
     JOIN public.classes c ON ((c.id = s.class_id)))
     JOIN public.academic_years ay ON ((ay.id = c.academic_year_id)))
     JOIN public.attendance_session_roster r ON ((r.session_id = s.id)))
     LEFT JOIN public.student_attendances a ON (((a.session_id = r.session_id) AND (a.student_id = r.student_id))))
  WHERE ((s.class_subject_id IS NULL) AND (NOT ay.is_demo));
```

### `student_recap_source_totals`

```sql
--
-- Name: student_recap_source_totals; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.student_recap_source_totals AS
 SELECT school_id,
    class_id,
    student_id,
    (EXTRACT(month FROM tanggal))::smallint AS bulan,
    (EXTRACT(year FROM tanggal))::smallint AS tahun,
    (count(*))::integer AS total_dijadwalkan,
    (count(*) FILTER (WHERE (status IS NULL)))::integer AS total_belum_tercatat,
    (count(*) FILTER (WHERE ((status)::text = 'hadir'::text)))::integer AS total_hadir,
    (count(*) FILTER (WHERE ((status)::text = 'sakit'::text)))::integer AS total_sakit,
    (count(*) FILTER (WHERE ((status)::text = 'izin'::text)))::integer AS total_izin,
    (count(*) FILTER (WHERE ((status)::text = 'alpa'::text)))::integer AS total_alpa,
    round(((100.0 * (count(*) FILTER (WHERE ((status)::text = 'hadir'::text)))::numeric) / (count(*))::numeric), 2) AS persentase_hadir,
    encode(sha256(convert_to((jsonb_agg(jsonb_build_array(tanggal, session_id, is_locked, status, keterangan, attendance_revision) ORDER BY tanggal, session_id))::text, 'UTF8'::name)), 'hex'::text) AS source_revision
   FROM public.student_recap_daily_source
  GROUP BY school_id, class_id, student_id, (EXTRACT(month FROM tanggal)), (EXTRACT(year FROM tanggal));
```

### `discipline_school_students`

```sql
--
-- Name: discipline_school_students; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.discipline_school_students AS
 SELECT DISTINCT ce.student_id,
    ay.school_id
   FROM ((public.class_enrollments ce
     JOIN public.classes c ON ((c.id = ce.class_id)))
     JOIN public.academic_years ay ON ((ay.id = c.academic_year_id)));
```

### `discipline_scoped_violations`

```sql
--
-- Name: discipline_scoped_violations; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.discipline_scoped_violations AS
 SELECT sv.id,
    sv.school_id,
    sv.inspection_id,
    sv.student_id,
    sv.violation_type_id,
    sv.poin,
    sv.keterangan,
    sv.tindak_lanjut,
    sv.tanggal,
    sv.created_at
   FROM ((public.student_violations sv
     JOIN public.discipline_school_students ds ON (((ds.student_id = sv.student_id) AND (ds.school_id = sv.school_id))))
     JOIN public.violation_types vt ON (((vt.id = sv.violation_type_id) AND (vt.school_id = sv.school_id))))
  WHERE ((sv.inspection_id IS NULL) OR (EXISTS ( SELECT 1
           FROM (((((public.discipline_inspections di
             JOIN public.class_enrollments ce ON (((ce.class_id = di.class_id) AND (ce.student_id = sv.student_id))))
             JOIN public.classes c ON ((c.id = di.class_id)))
             JOIN public.academic_years ay ON (((ay.id = c.academic_year_id) AND (ay.school_id = di.school_id))))
             JOIN public.staff st ON ((st.id = di.inspector_id)))
             JOIN public.users u ON (((u.id = st.user_id) AND (u.school_id = di.school_id))))
          WHERE ((di.id = sv.inspection_id) AND (di.school_id = sv.school_id) AND (di.tanggal = sv.tanggal)))));
```

### `dispensation_metadata`

```sql
--
-- Name: dispensation_metadata; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.dispensation_metadata AS
 SELECT d.id,
    d.school_id,
    d.student_id,
    st.nama AS student_name,
    c.id AS class_id,
    c.nama_kelas AS class_name,
    d.submitted_by,
    d.request_id,
    d.category,
    d.starts_on,
    d.ends_on,
    d.note,
    d.filename,
    d.mime_type,
    d.document_hash,
    octet_length(d.document) AS document_size,
    d.status,
    d.decided_by,
    d.decided_at,
    d.decision_reason,
    d.created_at
   FROM (((public.dispensation_requests d
     JOIN public.classes c ON ((c.id = d.class_id)))
     JOIN public.academic_years ay ON (((ay.id = c.academic_year_id) AND (ay.school_id = d.school_id))))
     JOIN public.students st ON (((st.id = d.student_id) AND (st.school_id = d.school_id))));
```

---

## 6. Fungsi & trigger

| Fungsi | Trigger | Efek |
|---|---|---|
| `invalidate_user_auth()` | `invalidate_user_auth` pada `users` (BEFORE UPDATE OF `password_hash`, `school_id`, `is_active`) | Menambah `users.auth_version` sehingga token JWT lama otomatis ditolak. |
| `invalidate_user_auth_on_role_removal()` | `invalidate_user_auth_on_role_removal` pada `user_roles` (AFTER DELETE / UPDATE) | Menambah `auth_version` user yang perannya diubah/dihapus. |
| `snapshot_attendance_session_roster()` | `snapshot_attendance_session_roster` pada `attendance_sessions` (AFTER INSERT) | Menyalin siswa aktif di kelas ke `attendance_session_roster` pada saat sesi presensi dibuat. |

### `invalidate_user_auth()`

```sql
--
-- Name: invalidate_user_auth(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.invalidate_user_auth() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF ROW(OLD.password_hash, OLD.school_id, OLD.is_active)
       IS DISTINCT FROM ROW(NEW.password_hash, NEW.school_id, NEW.is_active) THEN
        NEW.auth_version := OLD.auth_version + 1;
    END IF;
    RETURN NEW;
END
$$;
```

### `invalidate_user_auth_on_role_removal()`

```sql
--
-- Name: invalidate_user_auth_on_role_removal(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.invalidate_user_auth_on_role_removal() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        UPDATE users SET auth_version = auth_version + 1 WHERE id = OLD.user_id;
    ELSIF ROW(OLD.user_id, OLD.role_id) IS DISTINCT FROM ROW(NEW.user_id, NEW.role_id) THEN
        UPDATE users SET auth_version = auth_version + 1 WHERE id = OLD.user_id;
    END IF;
    RETURN NULL;
END
$$;
```

### `snapshot_attendance_session_roster()`

```sql
--
-- Name: snapshot_attendance_session_roster(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.snapshot_attendance_session_roster() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    INSERT INTO attendance_session_roster (session_id, student_id)
    SELECT NEW.id, ce.student_id
    FROM class_enrollments ce
    JOIN students st ON st.id = ce.student_id
    WHERE ce.class_id = NEW.class_id
      AND ce.status = 'aktif'
      AND st.is_active
      AND ce.tgl_masuk <= NEW.tanggal;
    RETURN NULL;
END
$$;


SET default_tablespace = '';

SET default_table_access_method = heap;
```

---

## 7. Indeks parsial penting

Selain primary key dan foreign key, skema memakai beberapa **unique index parsial** untuk aturan bisnis:

| Indeks | Tabel | Aturan |
|---|---|---|
| `uq_academic_years` | `academic_years` | Satu `(school_id, nama, semester)` untuk tahun ajaran non-demo. |
| `uq_academic_years_active` | `academic_years` | Hanya boleh satu tahun ajaran `is_active` per sekolah. |
| `classes_period_homeroom_unique` | `classes` | Satu guru hanya boleh menjadi wali kelas satu kelas per tahun ajaran. |
| `uq_attendance_sessions_daily` | `attendance_sessions` | Satu sesi presensi harian per `(class_id, tanggal)` (tanpa mapel). |
| `uq_attendance_sessions_subject` | `attendance_sessions` | Satu sesi per `(class_id, class_subject_id, tanggal)` untuk presensi mapel. |
| `uq_class_enrollments_active` | `class_enrollments` | Siswa hanya boleh punya satu penempatan `status = 'aktif'`. |
| `uq_subjects_shared_kode` | `subjects` | Kode mapel unik untuk mapel bersama (`school_id IS NULL`). |
| `idx_student_recaps_locked_class_period` | `student_attendance_recaps` | Indeks parsial untuk rekap yang sudah `dikunci`. |

---

## 8. Multi-tenancy (school scoping)

Setiap tabel data utama menyimpan `school_id` dan berelasi ke `schools(id)`. Aturan penting:

- `schools.id` adalah batas tenant; semua query API difilter berdasarkan `school_id` dari JWT.
- `users` punya `UNIQUE (id, school_id)` dan `staff`, `dispensation_requests`, `qr_sessions` memakai FK komposit `(user_id, school_id)` agar user tidak bisa dirujuk lintas sekolah.
- `students.school_id` memiliki constraint `chk_students_school_known CHECK (school_id IS NOT NULL) NOT VALID` (migrasi 000015) — baris lama tanpa bukti kepemilikan dibiarkan untuk resolusi manual.
- `violation_types`, `subjects`, dan `student_violations` memakai FK komposit `(id, school_id)` / `(violation_type_id, school_id)`.
- `discipline_school_students` dan `discipline_scoped_violations` memvalidasi kepemilikan siswa melalui jalur enrollment → kelas → tahun ajaran.

---

## 9. SQL DDL lengkap

Di bawah ini adalah **dump skema lengkap** (hasil `pg_dump --schema-only --no-owner --no-privileges`
dari database `app`), termasuk semua tabel, view, fungsi, trigger, constraint, indeks, dan FK.
Urutan pernyataan sesuai output `pg_dump` sehingga dapat dijalankan berurutan pada database kosong
(setelah membuat database dan role `app`).

> Catatan: `schema_migrations` (tabel milik `golang-migrate`) tidak disertakan karena dikelola oleh
> tool migrasi, bukan bagian skema aplikasi.

```sql
--
-- Name: invalidate_user_auth(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.invalidate_user_auth() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF ROW(OLD.password_hash, OLD.school_id, OLD.is_active)
       IS DISTINCT FROM ROW(NEW.password_hash, NEW.school_id, NEW.is_active) THEN
        NEW.auth_version := OLD.auth_version + 1;
    END IF;
    RETURN NEW;
END
$$;


--
-- Name: invalidate_user_auth_on_role_removal(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.invalidate_user_auth_on_role_removal() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        UPDATE users SET auth_version = auth_version + 1 WHERE id = OLD.user_id;
    ELSIF ROW(OLD.user_id, OLD.role_id) IS DISTINCT FROM ROW(NEW.user_id, NEW.role_id) THEN
        UPDATE users SET auth_version = auth_version + 1 WHERE id = OLD.user_id;
    END IF;
    RETURN NULL;
END
$$;


--
-- Name: snapshot_attendance_session_roster(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.snapshot_attendance_session_roster() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    INSERT INTO attendance_session_roster (session_id, student_id)
    SELECT NEW.id, ce.student_id
    FROM class_enrollments ce
    JOIN students st ON st.id = ce.student_id
    WHERE ce.class_id = NEW.class_id
      AND ce.status = 'aktif'
      AND st.is_active
      AND ce.tgl_masuk <= NEW.tanggal;
    RETURN NULL;
END
$$;


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: academic_years; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.academic_years (
    id bigint NOT NULL,
    nama character varying(20) NOT NULL,
    semester character varying(10) NOT NULL,
    tgl_mulai date NOT NULL,
    tgl_selesai date NOT NULL,
    is_active boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    school_id bigint NOT NULL,
    is_demo boolean DEFAULT false NOT NULL,
    CONSTRAINT chk_academic_years_semester CHECK (((semester)::text = ANY ((ARRAY['ganjil'::character varying, 'genap'::character varying])::text[]))),
    CONSTRAINT chk_academic_years_tanggal CHECK ((tgl_selesai > tgl_mulai)),
    CONSTRAINT chk_demo_academic_year_inactive CHECK (((NOT is_demo) OR (NOT is_active)))
);


--
-- Name: academic_years_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.academic_years ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.academic_years_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: attendance_session_roster; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.attendance_session_roster (
    session_id bigint NOT NULL,
    student_id bigint NOT NULL
);


--
-- Name: attendance_sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.attendance_sessions (
    id bigint NOT NULL,
    class_id bigint NOT NULL,
    class_subject_id bigint,
    recorded_by bigint NOT NULL,
    tanggal date NOT NULL,
    is_locked boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: attendance_sessions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.attendance_sessions ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.attendance_sessions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: class_enrollments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.class_enrollments (
    id bigint NOT NULL,
    class_id bigint NOT NULL,
    student_id bigint NOT NULL,
    status character varying(15) DEFAULT 'aktif'::character varying NOT NULL,
    tgl_masuk date DEFAULT CURRENT_DATE NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT chk_class_enrollments_status CHECK (((status)::text = ANY ((ARRAY['aktif'::character varying, 'naik_kelas'::character varying, 'pindah'::character varying, 'lulus'::character varying, 'keluar'::character varying])::text[])))
);


--
-- Name: class_enrollments_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.class_enrollments ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.class_enrollments_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: class_subjects; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.class_subjects (
    id bigint NOT NULL,
    class_id bigint NOT NULL,
    subject_id bigint NOT NULL,
    teacher_id bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: class_subjects_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.class_subjects ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.class_subjects_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: classes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.classes (
    id bigint NOT NULL,
    academic_year_id bigint NOT NULL,
    wali_kelas_id bigint,
    nama_kelas character varying(20) NOT NULL,
    tingkat smallint NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT chk_classes_tingkat CHECK (((tingkat >= 1) AND (tingkat <= 12)))
);


--
-- Name: classes_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.classes ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.classes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: counseling_records; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.counseling_records (
    id bigint NOT NULL,
    school_id bigint DEFAULT 1 NOT NULL,
    student_id bigint NOT NULL,
    counselor_id bigint,
    tanggal date DEFAULT CURRENT_DATE NOT NULL,
    topik character varying(200) NOT NULL,
    catatan text,
    tindak_lanjut character varying(200),
    status character varying(20) DEFAULT 'scheduled'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    revision bigint DEFAULT 1 NOT NULL,
    CONSTRAINT chk_counseling_status CHECK (((status)::text = ANY ((ARRAY['scheduled'::character varying, 'ongoing'::character varying, 'completed'::character varying])::text[]))),
    CONSTRAINT counseling_records_revision_check CHECK ((revision > 0))
);


--
-- Name: counseling_records_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.counseling_records ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.counseling_records_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: discipline_inspections; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.discipline_inspections (
    id bigint NOT NULL,
    school_id bigint DEFAULT 1 NOT NULL,
    class_id bigint NOT NULL,
    inspector_id bigint NOT NULL,
    tanggal date NOT NULL,
    jumlah_diperiksa integer DEFAULT 0 NOT NULL,
    catatan text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT chk_discipline_inspections_jumlah CHECK ((jumlah_diperiksa >= 0))
);


--
-- Name: discipline_inspections_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.discipline_inspections ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.discipline_inspections_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: discipline_school_students; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.discipline_school_students AS
 SELECT DISTINCT ce.student_id,
    ay.school_id
   FROM ((public.class_enrollments ce
     JOIN public.classes c ON ((c.id = ce.class_id)))
     JOIN public.academic_years ay ON ((ay.id = c.academic_year_id)));


--
-- Name: staff; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.staff (
    id bigint NOT NULL,
    user_id bigint,
    nip character varying(30),
    nama character varying(100) NOT NULL,
    jabatan character varying(50),
    no_hp character varying(20),
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: student_violations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.student_violations (
    id bigint NOT NULL,
    school_id bigint DEFAULT 1 NOT NULL,
    inspection_id bigint,
    student_id bigint NOT NULL,
    violation_type_id bigint NOT NULL,
    poin integer DEFAULT 0 NOT NULL,
    keterangan text,
    tindak_lanjut character varying(100),
    tanggal date DEFAULT CURRENT_DATE NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    incident_class_id bigint,
    CONSTRAINT chk_student_violations_poin CHECK ((poin >= 0))
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id bigint NOT NULL,
    username character varying(254) NOT NULL,
    password_hash character varying(255) NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    school_id bigint NOT NULL,
    auth_version bigint DEFAULT 1 NOT NULL
);


--
-- Name: violation_types; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.violation_types (
    id bigint NOT NULL,
    school_id bigint DEFAULT 1 NOT NULL,
    kode character varying(20) NOT NULL,
    nama character varying(100) NOT NULL,
    kategori character varying(20) NOT NULL,
    poin_default integer DEFAULT 0 NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT chk_violation_types_kategori CHECK (((kategori)::text = ANY ((ARRAY['atribut'::character varying, 'kerapihan'::character varying, 'perilaku'::character varying, 'lainnya'::character varying])::text[]))),
    CONSTRAINT chk_violation_types_poin CHECK ((poin_default >= 0))
);


--
-- Name: discipline_scoped_violations; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.discipline_scoped_violations AS
 SELECT sv.id,
    sv.school_id,
    sv.inspection_id,
    sv.student_id,
    sv.violation_type_id,
    sv.poin,
    sv.keterangan,
    sv.tindak_lanjut,
    sv.tanggal,
    sv.created_at
   FROM ((public.student_violations sv
     JOIN public.discipline_school_students ds ON (((ds.student_id = sv.student_id) AND (ds.school_id = sv.school_id))))
     JOIN public.violation_types vt ON (((vt.id = sv.violation_type_id) AND (vt.school_id = sv.school_id))))
  WHERE ((sv.inspection_id IS NULL) OR (EXISTS ( SELECT 1
           FROM (((((public.discipline_inspections di
             JOIN public.class_enrollments ce ON (((ce.class_id = di.class_id) AND (ce.student_id = sv.student_id))))
             JOIN public.classes c ON ((c.id = di.class_id)))
             JOIN public.academic_years ay ON (((ay.id = c.academic_year_id) AND (ay.school_id = di.school_id))))
             JOIN public.staff st ON ((st.id = di.inspector_id)))
             JOIN public.users u ON (((u.id = st.user_id) AND (u.school_id = di.school_id))))
          WHERE ((di.id = sv.inspection_id) AND (di.school_id = sv.school_id) AND (di.tanggal = sv.tanggal)))));


--
-- Name: dispensation_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.dispensation_requests (
    id bigint NOT NULL,
    school_id bigint NOT NULL,
    class_id bigint NOT NULL,
    student_id bigint NOT NULL,
    submitted_by bigint NOT NULL,
    request_id uuid NOT NULL,
    category character varying(5) NOT NULL,
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    note character varying(1000) DEFAULT ''::character varying NOT NULL,
    filename character varying(255) NOT NULL,
    mime_type character varying(30) NOT NULL,
    document_hash character varying(64) NOT NULL,
    document bytea NOT NULL,
    status character varying(8) DEFAULT 'pending'::character varying NOT NULL,
    decided_by bigint,
    decided_at timestamp with time zone,
    decision_reason character varying(1000),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT dispensation_requests_category_check CHECK (((category)::text = ANY ((ARRAY['izin'::character varying, 'sakit'::character varying])::text[]))),
    CONSTRAINT dispensation_requests_check CHECK ((ends_on >= starts_on)),
    CONSTRAINT dispensation_requests_check1 CHECK (((((status)::text = 'pending'::text) AND (decided_by IS NULL) AND (decided_at IS NULL) AND (decision_reason IS NULL)) OR (((status)::text = ANY ((ARRAY['approved'::character varying, 'rejected'::character varying])::text[])) AND (decided_by IS NOT NULL) AND (decided_at IS NOT NULL)))),
    CONSTRAINT dispensation_requests_check2 CHECK ((((status)::text <> 'rejected'::text) OR (NULLIF(btrim((COALESCE(decision_reason, ''::character varying))::text), ''::text) IS NOT NULL))),
    CONSTRAINT dispensation_requests_document_check CHECK (((octet_length(document) >= 1) AND (octet_length(document) <= 5242880))),
    CONSTRAINT dispensation_requests_mime_type_check CHECK (((mime_type)::text = ANY ((ARRAY['application/pdf'::character varying, 'image/jpeg'::character varying, 'image/png'::character varying])::text[]))),
    CONSTRAINT dispensation_requests_status_check CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'approved'::character varying, 'rejected'::character varying])::text[])))
);


--
-- Name: students; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.students (
    id bigint NOT NULL,
    nis character varying(20),
    nisn character varying(20),
    nama character varying(100) NOT NULL,
    jenis_kelamin character(1) NOT NULL,
    no_hp_ortu character varying(20),
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    school_id bigint,
    CONSTRAINT chk_students_jk CHECK ((jenis_kelamin = ANY (ARRAY['L'::bpchar, 'P'::bpchar])))
);


--
-- Name: dispensation_metadata; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.dispensation_metadata AS
 SELECT d.id,
    d.school_id,
    d.student_id,
    st.nama AS student_name,
    c.id AS class_id,
    c.nama_kelas AS class_name,
    d.submitted_by,
    d.request_id,
    d.category,
    d.starts_on,
    d.ends_on,
    d.note,
    d.filename,
    d.mime_type,
    d.document_hash,
    octet_length(d.document) AS document_size,
    d.status,
    d.decided_by,
    d.decided_at,
    d.decision_reason,
    d.created_at
   FROM (((public.dispensation_requests d
     JOIN public.classes c ON ((c.id = d.class_id)))
     JOIN public.academic_years ay ON (((ay.id = c.academic_year_id) AND (ay.school_id = d.school_id))))
     JOIN public.students st ON (((st.id = d.student_id) AND (st.school_id = d.school_id))));


--
-- Name: dispensation_requests_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.dispensation_requests ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.dispensation_requests_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: holidays; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.holidays (
    id bigint NOT NULL,
    academic_year_id bigint NOT NULL,
    tanggal date NOT NULL,
    keterangan character varying(150) NOT NULL,
    jenis character varying(20) DEFAULT 'nasional'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT chk_holidays_jenis CHECK (((jenis)::text = ANY ((ARRAY['nasional'::character varying, 'cuti_bersama'::character varying, 'sekolah'::character varying])::text[])))
);


--
-- Name: holidays_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.holidays ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.holidays_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: parent_summons; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.parent_summons (
    id bigint NOT NULL,
    school_id bigint DEFAULT 1 NOT NULL,
    student_id bigint NOT NULL,
    created_by bigint,
    nomor_surat character varying(80) NOT NULL,
    tanggal_surat date DEFAULT CURRENT_DATE NOT NULL,
    jadwal_pertemuan timestamp with time zone NOT NULL,
    ruangan character varying(120) DEFAULT 'Ruang Bimbingan Konseling (BK)'::character varying NOT NULL,
    alasan text NOT NULL,
    nama_ortu character varying(100),
    no_hp_ortu character varying(25),
    status character varying(20) DEFAULT 'draft'::character varying NOT NULL,
    sent_at timestamp with time zone,
    completed_at timestamp with time zone,
    catatan_hasil text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    request_key character varying(36),
    request_hash text,
    CONSTRAINT chk_parent_summons_status CHECK (((status)::text = ANY ((ARRAY['draft'::character varying, 'sent'::character varying, 'completed'::character varying])::text[])))
);


--
-- Name: parent_summons_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.parent_summons ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.parent_summons_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: qr_sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.qr_sessions (
    id bigint NOT NULL,
    created_by bigint NOT NULL,
    token_qr character varying(64) NOT NULL,
    tanggal date NOT NULL,
    tipe_sesi character varying(10) NOT NULL,
    jam_buka time without time zone NOT NULL,
    jam_tutup time without time zone NOT NULL,
    batas_terlambat time without time zone,
    rotasi_detik integer DEFAULT 30 NOT NULL,
    status character varying(10) DEFAULT 'aktif'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    school_id bigint NOT NULL,
    CONSTRAINT chk_qr_sessions_jam CHECK ((jam_tutup > jam_buka)),
    CONSTRAINT chk_qr_sessions_rotasi CHECK ((rotasi_detik >= 0)),
    CONSTRAINT chk_qr_sessions_status CHECK (((status)::text = ANY ((ARRAY['aktif'::character varying, 'selesai'::character varying])::text[]))),
    CONSTRAINT chk_qr_sessions_tipe CHECK (((tipe_sesi)::text = ANY ((ARRAY['masuk'::character varying, 'pulang'::character varying])::text[])))
);


--
-- Name: qr_sessions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.qr_sessions ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.qr_sessions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: revoked_access_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.revoked_access_tokens (
    token_id uuid NOT NULL,
    expires_at timestamp with time zone NOT NULL
);


--
-- Name: roles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.roles (
    id bigint NOT NULL,
    kode character varying(30) NOT NULL,
    nama character varying(60) NOT NULL,
    deskripsi text,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: roles_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.roles ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.roles_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: school_audit_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.school_audit_events (
    id bigint NOT NULL,
    school_id bigint NOT NULL,
    actor_id bigint NOT NULL,
    action text NOT NULL,
    resource_id bigint,
    request_id text NOT NULL,
    status integer,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT school_audit_events_status_check CHECK (((status >= 100) AND (status <= 599)))
);


--
-- Name: school_audit_events_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.school_audit_events ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.school_audit_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: schools; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.schools (
    id bigint NOT NULL,
    npsn character varying(8) NOT NULL,
    nama character varying(120) NOT NULL,
    jenjang character varying(20) NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    time_zone text DEFAULT 'Asia/Jakarta'::text NOT NULL,
    CONSTRAINT chk_schools_npsn CHECK (((npsn)::text ~ '^[0-9]{8}$'::text)),
    CONSTRAINT chk_schools_time_zone CHECK (((time_zone <> ''::text) AND (time_zone <> 'Local'::text)))
);


--
-- Name: schools_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.schools ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.schools_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: staff_attendance_recaps; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.staff_attendance_recaps (
    id bigint NOT NULL,
    staff_id bigint NOT NULL,
    verified_by bigint,
    bulan smallint NOT NULL,
    tahun smallint NOT NULL,
    total_hari_kerja integer DEFAULT 0 NOT NULL,
    total_hadir integer DEFAULT 0 NOT NULL,
    total_terlambat integer DEFAULT 0 NOT NULL,
    total_izin integer DEFAULT 0 NOT NULL,
    total_sakit integer DEFAULT 0 NOT NULL,
    total_alpa integer DEFAULT 0 NOT NULL,
    persentase_hadir numeric(5,2) DEFAULT 0 NOT NULL,
    status_kunci character varying(10) DEFAULT 'draft'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    total_belum_tercatat integer DEFAULT 0 NOT NULL,
    source_revision text,
    CONSTRAINT chk_staff_recaps_bulan CHECK (((bulan >= 1) AND (bulan <= 12))),
    CONSTRAINT chk_staff_recaps_status CHECK (((status_kunci)::text = ANY ((ARRAY['draft'::character varying, 'dikunci'::character varying])::text[]))),
    CONSTRAINT chk_staff_recaps_total CHECK (((total_hari_kerja >= 0) AND (total_hadir >= 0) AND (total_terlambat >= 0) AND (total_izin >= 0) AND (total_sakit >= 0) AND (total_alpa >= 0)))
);


--
-- Name: staff_attendance_recaps_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.staff_attendance_recaps ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.staff_attendance_recaps_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: staff_attendances; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.staff_attendances (
    id bigint NOT NULL,
    staff_id bigint NOT NULL,
    masuk_session_id bigint,
    pulang_session_id bigint,
    corrected_by bigint,
    tanggal date NOT NULL,
    jam_masuk timestamp with time zone,
    jam_pulang timestamp with time zone,
    status character varying(10) NOT NULL,
    metode character varying(10) DEFAULT 'qr'::character varying NOT NULL,
    keterangan text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    revision bigint DEFAULT 1 NOT NULL,
    CONSTRAINT chk_staff_attendances_metode CHECK (((metode)::text = ANY ((ARRAY['qr'::character varying, 'manual'::character varying])::text[]))),
    CONSTRAINT chk_staff_attendances_status CHECK (((status)::text = ANY ((ARRAY['hadir'::character varying, 'terlambat'::character varying, 'izin'::character varying, 'sakit'::character varying, 'alpa'::character varying])::text[]))),
    CONSTRAINT staff_attendances_revision_check CHECK ((revision > 0))
);


--
-- Name: staff_attendances_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.staff_attendances ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.staff_attendances_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: staff_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.staff ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.staff_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: student_attendance_recaps; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.student_attendance_recaps (
    id bigint NOT NULL,
    student_id bigint NOT NULL,
    class_id bigint NOT NULL,
    verified_by bigint,
    bulan smallint NOT NULL,
    tahun smallint NOT NULL,
    total_hadir integer DEFAULT 0 NOT NULL,
    total_sakit integer DEFAULT 0 NOT NULL,
    total_izin integer DEFAULT 0 NOT NULL,
    total_alpa integer DEFAULT 0 NOT NULL,
    persentase_hadir numeric(5,2) DEFAULT 0 NOT NULL,
    status_kunci character varying(10) DEFAULT 'draft'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    total_dijadwalkan integer DEFAULT 0 NOT NULL,
    total_belum_tercatat integer DEFAULT 0 NOT NULL,
    source_revision text,
    CONSTRAINT chk_student_recaps_bulan CHECK (((bulan >= 1) AND (bulan <= 12))),
    CONSTRAINT chk_student_recaps_status CHECK (((status_kunci)::text = ANY ((ARRAY['draft'::character varying, 'dikunci'::character varying])::text[]))),
    CONSTRAINT chk_student_recaps_total CHECK (((total_hadir >= 0) AND (total_sakit >= 0) AND (total_izin >= 0) AND (total_alpa >= 0)))
);


--
-- Name: student_attendance_recaps_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.student_attendance_recaps ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.student_attendance_recaps_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: student_attendances; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.student_attendances (
    id bigint NOT NULL,
    session_id bigint NOT NULL,
    student_id bigint NOT NULL,
    status character varying(10) NOT NULL,
    keterangan text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    revision bigint DEFAULT 1 NOT NULL,
    CONSTRAINT chk_student_attendances_status CHECK (((status)::text = ANY ((ARRAY['hadir'::character varying, 'sakit'::character varying, 'izin'::character varying, 'alpa'::character varying])::text[]))),
    CONSTRAINT student_attendances_revision_check CHECK ((revision > 0))
);


--
-- Name: student_attendances_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.student_attendances ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.student_attendances_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: student_recap_daily_source; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.student_recap_daily_source AS
 SELECT ay.school_id,
    s.class_id,
    r.student_id,
    s.id AS session_id,
    s.tanggal,
        CASE
            WHEN s.is_locked THEN a.status
            ELSE NULL::character varying
        END AS status,
        CASE
            WHEN s.is_locked THEN a.keterangan
            ELSE NULL::text
        END AS keterangan,
    s.is_locked,
    COALESCE(a.revision, (0)::bigint) AS attendance_revision
   FROM ((((public.attendance_sessions s
     JOIN public.classes c ON ((c.id = s.class_id)))
     JOIN public.academic_years ay ON ((ay.id = c.academic_year_id)))
     JOIN public.attendance_session_roster r ON ((r.session_id = s.id)))
     LEFT JOIN public.student_attendances a ON (((a.session_id = r.session_id) AND (a.student_id = r.student_id))))
  WHERE ((s.class_subject_id IS NULL) AND (NOT ay.is_demo));


--
-- Name: student_recap_source_totals; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.student_recap_source_totals AS
 SELECT school_id,
    class_id,
    student_id,
    (EXTRACT(month FROM tanggal))::smallint AS bulan,
    (EXTRACT(year FROM tanggal))::smallint AS tahun,
    (count(*))::integer AS total_dijadwalkan,
    (count(*) FILTER (WHERE (status IS NULL)))::integer AS total_belum_tercatat,
    (count(*) FILTER (WHERE ((status)::text = 'hadir'::text)))::integer AS total_hadir,
    (count(*) FILTER (WHERE ((status)::text = 'sakit'::text)))::integer AS total_sakit,
    (count(*) FILTER (WHERE ((status)::text = 'izin'::text)))::integer AS total_izin,
    (count(*) FILTER (WHERE ((status)::text = 'alpa'::text)))::integer AS total_alpa,
    round(((100.0 * (count(*) FILTER (WHERE ((status)::text = 'hadir'::text)))::numeric) / (count(*))::numeric), 2) AS persentase_hadir,
    encode(sha256(convert_to((jsonb_agg(jsonb_build_array(tanggal, session_id, is_locked, status, keterangan, attendance_revision) ORDER BY tanggal, session_id))::text, 'UTF8'::name)), 'hex'::text) AS source_revision
   FROM public.student_recap_daily_source
  GROUP BY school_id, class_id, student_id, (EXTRACT(month FROM tanggal)), (EXTRACT(year FROM tanggal));


--
-- Name: student_violations_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.student_violations ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.student_violations_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: students_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.students ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.students_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: subjects; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.subjects (
    id bigint NOT NULL,
    kode character varying(20) NOT NULL,
    nama character varying(100) NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    school_id bigint
);


--
-- Name: subjects_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.subjects ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.subjects_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: summons_counters; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.summons_counters (
    school_id bigint NOT NULL,
    period date NOT NULL,
    last_number bigint NOT NULL
);


--
-- Name: user_roles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_roles (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    role_id bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: user_roles_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.user_roles ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.user_roles_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: users_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.users ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: violation_types_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.violation_types ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.violation_types_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: academic_years academic_years_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.academic_years
    ADD CONSTRAINT academic_years_pkey PRIMARY KEY (id);


--
-- Name: attendance_session_roster attendance_session_roster_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_session_roster
    ADD CONSTRAINT attendance_session_roster_pkey PRIMARY KEY (session_id, student_id);


--
-- Name: attendance_sessions attendance_sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_sessions
    ADD CONSTRAINT attendance_sessions_pkey PRIMARY KEY (id);


--
-- Name: students chk_students_school_known; Type: CHECK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE public.students
    ADD CONSTRAINT chk_students_school_known CHECK ((school_id IS NOT NULL)) NOT VALID;


--
-- Name: class_enrollments class_enrollments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.class_enrollments
    ADD CONSTRAINT class_enrollments_pkey PRIMARY KEY (id);


--
-- Name: class_subjects class_subjects_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.class_subjects
    ADD CONSTRAINT class_subjects_pkey PRIMARY KEY (id);


--
-- Name: classes classes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.classes
    ADD CONSTRAINT classes_pkey PRIMARY KEY (id);


--
-- Name: counseling_records counseling_records_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.counseling_records
    ADD CONSTRAINT counseling_records_pkey PRIMARY KEY (id);


--
-- Name: discipline_inspections discipline_inspections_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.discipline_inspections
    ADD CONSTRAINT discipline_inspections_pkey PRIMARY KEY (id);


--
-- Name: dispensation_requests dispensation_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dispensation_requests
    ADD CONSTRAINT dispensation_requests_pkey PRIMARY KEY (id);


--
-- Name: dispensation_requests dispensation_requests_school_id_submitted_by_request_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dispensation_requests
    ADD CONSTRAINT dispensation_requests_school_id_submitted_by_request_id_key UNIQUE (school_id, submitted_by, request_id);


--
-- Name: holidays holidays_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.holidays
    ADD CONSTRAINT holidays_pkey PRIMARY KEY (id);


--
-- Name: parent_summons parent_summons_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.parent_summons
    ADD CONSTRAINT parent_summons_pkey PRIMARY KEY (id);


--
-- Name: qr_sessions qr_sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.qr_sessions
    ADD CONSTRAINT qr_sessions_pkey PRIMARY KEY (id);


--
-- Name: revoked_access_tokens revoked_access_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revoked_access_tokens
    ADD CONSTRAINT revoked_access_tokens_pkey PRIMARY KEY (token_id);


--
-- Name: roles roles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (id);


--
-- Name: school_audit_events school_audit_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.school_audit_events
    ADD CONSTRAINT school_audit_events_pkey PRIMARY KEY (id);


--
-- Name: schools schools_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.schools
    ADD CONSTRAINT schools_pkey PRIMARY KEY (id);


--
-- Name: staff_attendance_recaps staff_attendance_recaps_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff_attendance_recaps
    ADD CONSTRAINT staff_attendance_recaps_pkey PRIMARY KEY (id);


--
-- Name: staff_attendances staff_attendances_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff_attendances
    ADD CONSTRAINT staff_attendances_pkey PRIMARY KEY (id);


--
-- Name: staff staff_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff
    ADD CONSTRAINT staff_pkey PRIMARY KEY (id);


--
-- Name: student_attendance_recaps student_attendance_recaps_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_attendance_recaps
    ADD CONSTRAINT student_attendance_recaps_pkey PRIMARY KEY (id);


--
-- Name: student_attendances student_attendances_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_attendances
    ADD CONSTRAINT student_attendances_pkey PRIMARY KEY (id);


--
-- Name: student_violations student_violations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_violations
    ADD CONSTRAINT student_violations_pkey PRIMARY KEY (id);


--
-- Name: students students_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.students
    ADD CONSTRAINT students_pkey PRIMARY KEY (id);


--
-- Name: subjects subjects_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.subjects
    ADD CONSTRAINT subjects_pkey PRIMARY KEY (id);


--
-- Name: summons_counters summons_counters_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.summons_counters
    ADD CONSTRAINT summons_counters_pkey PRIMARY KEY (school_id, period);


--
-- Name: class_enrollments uq_class_enrollments; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.class_enrollments
    ADD CONSTRAINT uq_class_enrollments UNIQUE (class_id, student_id);


--
-- Name: class_subjects uq_class_subjects; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.class_subjects
    ADD CONSTRAINT uq_class_subjects UNIQUE (class_id, subject_id);


--
-- Name: class_subjects uq_class_subjects_id_class; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.class_subjects
    ADD CONSTRAINT uq_class_subjects_id_class UNIQUE (id, class_id);


--
-- Name: classes uq_classes_nama; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.classes
    ADD CONSTRAINT uq_classes_nama UNIQUE (academic_year_id, nama_kelas);


--
-- Name: discipline_inspections uq_discipline_inspections; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.discipline_inspections
    ADD CONSTRAINT uq_discipline_inspections UNIQUE (class_id, tanggal);


--
-- Name: discipline_inspections uq_discipline_inspections_id_school; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.discipline_inspections
    ADD CONSTRAINT uq_discipline_inspections_id_school UNIQUE (id, school_id);


--
-- Name: holidays uq_holidays_academic_year_tanggal; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.holidays
    ADD CONSTRAINT uq_holidays_academic_year_tanggal UNIQUE (academic_year_id, tanggal);


--
-- Name: parent_summons uq_parent_summons_school_nomor; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.parent_summons
    ADD CONSTRAINT uq_parent_summons_school_nomor UNIQUE (school_id, nomor_surat);


--
-- Name: qr_sessions uq_qr_sessions_school_tanggal_tipe; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.qr_sessions
    ADD CONSTRAINT uq_qr_sessions_school_tanggal_tipe UNIQUE (school_id, tanggal, tipe_sesi);


--
-- Name: qr_sessions uq_qr_sessions_token; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.qr_sessions
    ADD CONSTRAINT uq_qr_sessions_token UNIQUE (token_qr);


--
-- Name: roles uq_roles_kode; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT uq_roles_kode UNIQUE (kode);


--
-- Name: schools uq_schools_npsn; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.schools
    ADD CONSTRAINT uq_schools_npsn UNIQUE (npsn);


--
-- Name: staff_attendances uq_staff_attendances; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff_attendances
    ADD CONSTRAINT uq_staff_attendances UNIQUE (staff_id, tanggal);


--
-- Name: staff uq_staff_nip; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff
    ADD CONSTRAINT uq_staff_nip UNIQUE (nip);


--
-- Name: staff_attendance_recaps uq_staff_recaps; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff_attendance_recaps
    ADD CONSTRAINT uq_staff_recaps UNIQUE (staff_id, bulan, tahun);


--
-- Name: staff uq_staff_user_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff
    ADD CONSTRAINT uq_staff_user_id UNIQUE (user_id);


--
-- Name: student_attendances uq_student_attendances; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_attendances
    ADD CONSTRAINT uq_student_attendances UNIQUE (session_id, student_id);


--
-- Name: student_attendance_recaps uq_student_recaps; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_attendance_recaps
    ADD CONSTRAINT uq_student_recaps UNIQUE (student_id, class_id, bulan, tahun);


--
-- Name: students uq_students_school_nis; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.students
    ADD CONSTRAINT uq_students_school_nis UNIQUE (school_id, nis);


--
-- Name: students uq_students_school_nisn; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.students
    ADD CONSTRAINT uq_students_school_nisn UNIQUE (school_id, nisn);


--
-- Name: subjects uq_subjects_school_kode; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.subjects
    ADD CONSTRAINT uq_subjects_school_kode UNIQUE (school_id, kode);


--
-- Name: parent_summons uq_summons_school_request; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.parent_summons
    ADD CONSTRAINT uq_summons_school_request UNIQUE (school_id, request_key);


--
-- Name: user_roles uq_user_roles; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT uq_user_roles UNIQUE (user_id, role_id);


--
-- Name: users uq_users_id_school; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT uq_users_id_school UNIQUE (id, school_id);


--
-- Name: users uq_users_username; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT uq_users_username UNIQUE (username);


--
-- Name: violation_types uq_violation_types_id_school; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.violation_types
    ADD CONSTRAINT uq_violation_types_id_school UNIQUE (id, school_id);


--
-- Name: violation_types uq_violation_types_school_kode; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.violation_types
    ADD CONSTRAINT uq_violation_types_school_kode UNIQUE (school_id, kode);


--
-- Name: user_roles user_roles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT user_roles_pkey PRIMARY KEY (id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: violation_types violation_types_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.violation_types
    ADD CONSTRAINT violation_types_pkey PRIMARY KEY (id);


--
-- Name: classes_period_homeroom_unique; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX classes_period_homeroom_unique ON public.classes USING btree (academic_year_id, wali_kelas_id) WHERE (wali_kelas_id IS NOT NULL);


--
-- Name: idx_academic_years_school_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_academic_years_school_id ON public.academic_years USING btree (school_id);


--
-- Name: idx_attendance_sessions_tanggal; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_attendance_sessions_tanggal ON public.attendance_sessions USING btree (tanggal);


--
-- Name: idx_class_enrollments_class; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_class_enrollments_class ON public.class_enrollments USING btree (class_id);


--
-- Name: idx_class_subjects_teacher; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_class_subjects_teacher ON public.class_subjects USING btree (teacher_id);


--
-- Name: idx_classes_wali_kelas; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_classes_wali_kelas ON public.classes USING btree (wali_kelas_id);


--
-- Name: idx_counseling_records_school; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_counseling_records_school ON public.counseling_records USING btree (school_id);


--
-- Name: idx_counseling_records_student; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_counseling_records_student ON public.counseling_records USING btree (student_id);


--
-- Name: idx_counseling_records_tanggal; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_counseling_records_tanggal ON public.counseling_records USING btree (tanggal);


--
-- Name: idx_discipline_inspections_school; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_discipline_inspections_school ON public.discipline_inspections USING btree (school_id);


--
-- Name: idx_discipline_inspections_tanggal; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_discipline_inspections_tanggal ON public.discipline_inspections USING btree (tanggal);


--
-- Name: idx_dispensations_school_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_dispensations_school_status ON public.dispensation_requests USING btree (school_id, status, id DESC);


--
-- Name: idx_dispensations_school_student; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_dispensations_school_student ON public.dispensation_requests USING btree (school_id, student_id, starts_on, ends_on);


--
-- Name: idx_holidays_academic_year; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_holidays_academic_year ON public.holidays USING btree (academic_year_id);


--
-- Name: idx_parent_summons_school; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_parent_summons_school ON public.parent_summons USING btree (school_id);


--
-- Name: idx_parent_summons_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_parent_summons_status ON public.parent_summons USING btree (status);


--
-- Name: idx_parent_summons_student; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_parent_summons_student ON public.parent_summons USING btree (student_id);


--
-- Name: idx_qr_sessions_school_tanggal; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_qr_sessions_school_tanggal ON public.qr_sessions USING btree (school_id, tanggal);


--
-- Name: idx_revoked_access_tokens_expiry; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_revoked_access_tokens_expiry ON public.revoked_access_tokens USING btree (expires_at);


--
-- Name: idx_staff_attendances_tanggal; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_staff_attendances_tanggal ON public.staff_attendances USING btree (tanggal);


--
-- Name: idx_student_attendances_student; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_student_attendances_student ON public.student_attendances USING btree (student_id);


--
-- Name: idx_student_recaps_class; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_student_recaps_class ON public.student_attendance_recaps USING btree (class_id, bulan, tahun);


--
-- Name: idx_student_recaps_locked_class_period; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_student_recaps_locked_class_period ON public.student_attendance_recaps USING btree (class_id, tahun, bulan) WHERE ((status_kunci)::text = 'dikunci'::text);


--
-- Name: idx_student_violations_school; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_student_violations_school ON public.student_violations USING btree (school_id);


--
-- Name: idx_student_violations_student; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_student_violations_student ON public.student_violations USING btree (student_id);


--
-- Name: idx_student_violations_tanggal; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_student_violations_tanggal ON public.student_violations USING btree (tanggal);


--
-- Name: idx_student_violations_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_student_violations_type ON public.student_violations USING btree (violation_type_id);


--
-- Name: idx_user_roles_role_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_roles_role_id ON public.user_roles USING btree (role_id);


--
-- Name: idx_users_school_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_users_school_id ON public.users USING btree (school_id);


--
-- Name: idx_violation_types_school; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_violation_types_school ON public.violation_types USING btree (school_id);


--
-- Name: school_audit_events_school_page; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX school_audit_events_school_page ON public.school_audit_events USING btree (school_id, id DESC);


--
-- Name: uq_academic_years; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_academic_years ON public.academic_years USING btree (school_id, nama, semester) WHERE (NOT is_demo);


--
-- Name: uq_academic_years_active; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_academic_years_active ON public.academic_years USING btree (school_id) WHERE is_active;


--
-- Name: uq_attendance_sessions_daily; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_attendance_sessions_daily ON public.attendance_sessions USING btree (class_id, tanggal) WHERE (class_subject_id IS NULL);


--
-- Name: uq_attendance_sessions_subject; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_attendance_sessions_subject ON public.attendance_sessions USING btree (class_id, class_subject_id, tanggal) WHERE (class_subject_id IS NOT NULL);


--
-- Name: uq_class_enrollments_active; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_class_enrollments_active ON public.class_enrollments USING btree (student_id) WHERE ((status)::text = 'aktif'::text);


--
-- Name: uq_subjects_shared_kode; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_subjects_shared_kode ON public.subjects USING btree (kode) WHERE (school_id IS NULL);


--
-- Name: users invalidate_user_auth; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER invalidate_user_auth BEFORE UPDATE OF password_hash, school_id, is_active ON public.users FOR EACH ROW EXECUTE FUNCTION public.invalidate_user_auth();


--
-- Name: user_roles invalidate_user_auth_on_role_removal; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER invalidate_user_auth_on_role_removal AFTER DELETE OR UPDATE OF user_id, role_id ON public.user_roles FOR EACH ROW EXECUTE FUNCTION public.invalidate_user_auth_on_role_removal();


--
-- Name: attendance_sessions snapshot_attendance_session_roster; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER snapshot_attendance_session_roster AFTER INSERT ON public.attendance_sessions FOR EACH ROW EXECUTE FUNCTION public.snapshot_attendance_session_roster();


--
-- Name: academic_years academic_years_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.academic_years
    ADD CONSTRAINT academic_years_school_id_fkey FOREIGN KEY (school_id) REFERENCES public.schools(id) ON DELETE RESTRICT;


--
-- Name: attendance_session_roster attendance_session_roster_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_session_roster
    ADD CONSTRAINT attendance_session_roster_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.attendance_sessions(id) ON DELETE CASCADE;


--
-- Name: attendance_session_roster attendance_session_roster_student_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_session_roster
    ADD CONSTRAINT attendance_session_roster_student_id_fkey FOREIGN KEY (student_id) REFERENCES public.students(id) ON DELETE RESTRICT;


--
-- Name: attendance_sessions attendance_sessions_class_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_sessions
    ADD CONSTRAINT attendance_sessions_class_id_fkey FOREIGN KEY (class_id) REFERENCES public.classes(id) ON DELETE RESTRICT;


--
-- Name: attendance_sessions attendance_sessions_recorded_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_sessions
    ADD CONSTRAINT attendance_sessions_recorded_by_fkey FOREIGN KEY (recorded_by) REFERENCES public.staff(id) ON DELETE RESTRICT;


--
-- Name: class_enrollments class_enrollments_class_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.class_enrollments
    ADD CONSTRAINT class_enrollments_class_id_fkey FOREIGN KEY (class_id) REFERENCES public.classes(id) ON DELETE RESTRICT;


--
-- Name: class_enrollments class_enrollments_student_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.class_enrollments
    ADD CONSTRAINT class_enrollments_student_id_fkey FOREIGN KEY (student_id) REFERENCES public.students(id) ON DELETE RESTRICT;


--
-- Name: class_subjects class_subjects_class_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.class_subjects
    ADD CONSTRAINT class_subjects_class_id_fkey FOREIGN KEY (class_id) REFERENCES public.classes(id) ON DELETE CASCADE;


--
-- Name: class_subjects class_subjects_subject_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.class_subjects
    ADD CONSTRAINT class_subjects_subject_id_fkey FOREIGN KEY (subject_id) REFERENCES public.subjects(id) ON DELETE RESTRICT;


--
-- Name: class_subjects class_subjects_teacher_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.class_subjects
    ADD CONSTRAINT class_subjects_teacher_id_fkey FOREIGN KEY (teacher_id) REFERENCES public.staff(id) ON DELETE RESTRICT;


--
-- Name: classes classes_academic_year_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.classes
    ADD CONSTRAINT classes_academic_year_id_fkey FOREIGN KEY (academic_year_id) REFERENCES public.academic_years(id) ON DELETE RESTRICT;


--
-- Name: classes classes_wali_kelas_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.classes
    ADD CONSTRAINT classes_wali_kelas_id_fkey FOREIGN KEY (wali_kelas_id) REFERENCES public.staff(id) ON DELETE SET NULL;


--
-- Name: counseling_records counseling_records_counselor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.counseling_records
    ADD CONSTRAINT counseling_records_counselor_id_fkey FOREIGN KEY (counselor_id) REFERENCES public.staff(id) ON DELETE SET NULL;


--
-- Name: counseling_records counseling_records_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.counseling_records
    ADD CONSTRAINT counseling_records_school_id_fkey FOREIGN KEY (school_id) REFERENCES public.schools(id) ON DELETE CASCADE;


--
-- Name: counseling_records counseling_records_student_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.counseling_records
    ADD CONSTRAINT counseling_records_student_id_fkey FOREIGN KEY (student_id) REFERENCES public.students(id) ON DELETE RESTRICT;


--
-- Name: discipline_inspections discipline_inspections_class_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.discipline_inspections
    ADD CONSTRAINT discipline_inspections_class_id_fkey FOREIGN KEY (class_id) REFERENCES public.classes(id) ON DELETE RESTRICT;


--
-- Name: discipline_inspections discipline_inspections_inspector_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.discipline_inspections
    ADD CONSTRAINT discipline_inspections_inspector_id_fkey FOREIGN KEY (inspector_id) REFERENCES public.staff(id) ON DELETE RESTRICT;


--
-- Name: discipline_inspections discipline_inspections_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.discipline_inspections
    ADD CONSTRAINT discipline_inspections_school_id_fkey FOREIGN KEY (school_id) REFERENCES public.schools(id) ON DELETE CASCADE;


--
-- Name: dispensation_requests dispensation_requests_class_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dispensation_requests
    ADD CONSTRAINT dispensation_requests_class_id_fkey FOREIGN KEY (class_id) REFERENCES public.classes(id);


--
-- Name: dispensation_requests dispensation_requests_decided_by_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dispensation_requests
    ADD CONSTRAINT dispensation_requests_decided_by_school_id_fkey FOREIGN KEY (decided_by, school_id) REFERENCES public.users(id, school_id);


--
-- Name: dispensation_requests dispensation_requests_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dispensation_requests
    ADD CONSTRAINT dispensation_requests_school_id_fkey FOREIGN KEY (school_id) REFERENCES public.schools(id) ON DELETE RESTRICT;


--
-- Name: dispensation_requests dispensation_requests_student_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dispensation_requests
    ADD CONSTRAINT dispensation_requests_student_id_fkey FOREIGN KEY (student_id) REFERENCES public.students(id);


--
-- Name: dispensation_requests dispensation_requests_submitted_by_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.dispensation_requests
    ADD CONSTRAINT dispensation_requests_submitted_by_school_id_fkey FOREIGN KEY (submitted_by, school_id) REFERENCES public.users(id, school_id);


--
-- Name: attendance_sessions fk_attendance_sessions_class_subject; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_sessions
    ADD CONSTRAINT fk_attendance_sessions_class_subject FOREIGN KEY (class_subject_id, class_id) REFERENCES public.class_subjects(id, class_id) ON DELETE RESTRICT;


--
-- Name: qr_sessions fk_qr_sessions_creator_school; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.qr_sessions
    ADD CONSTRAINT fk_qr_sessions_creator_school FOREIGN KEY (created_by, school_id) REFERENCES public.users(id, school_id);


--
-- Name: student_attendances fk_student_attendances_roster; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_attendances
    ADD CONSTRAINT fk_student_attendances_roster FOREIGN KEY (session_id, student_id) REFERENCES public.attendance_session_roster(session_id, student_id);


--
-- Name: student_violations fk_student_violations_inspection_school; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_violations
    ADD CONSTRAINT fk_student_violations_inspection_school FOREIGN KEY (inspection_id, school_id) REFERENCES public.discipline_inspections(id, school_id) ON DELETE CASCADE NOT VALID;


--
-- Name: student_violations fk_student_violations_type_school; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_violations
    ADD CONSTRAINT fk_student_violations_type_school FOREIGN KEY (violation_type_id, school_id) REFERENCES public.violation_types(id, school_id) ON DELETE RESTRICT NOT VALID;


--
-- Name: holidays holidays_academic_year_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.holidays
    ADD CONSTRAINT holidays_academic_year_id_fkey FOREIGN KEY (academic_year_id) REFERENCES public.academic_years(id) ON DELETE CASCADE;


--
-- Name: parent_summons parent_summons_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.parent_summons
    ADD CONSTRAINT parent_summons_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.staff(id) ON DELETE SET NULL;


--
-- Name: parent_summons parent_summons_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.parent_summons
    ADD CONSTRAINT parent_summons_school_id_fkey FOREIGN KEY (school_id) REFERENCES public.schools(id) ON DELETE CASCADE;


--
-- Name: parent_summons parent_summons_student_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.parent_summons
    ADD CONSTRAINT parent_summons_student_id_fkey FOREIGN KEY (student_id) REFERENCES public.students(id) ON DELETE RESTRICT;


--
-- Name: qr_sessions qr_sessions_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.qr_sessions
    ADD CONSTRAINT qr_sessions_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: qr_sessions qr_sessions_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.qr_sessions
    ADD CONSTRAINT qr_sessions_school_id_fkey FOREIGN KEY (school_id) REFERENCES public.schools(id) ON DELETE RESTRICT;


--
-- Name: school_audit_events school_audit_events_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.school_audit_events
    ADD CONSTRAINT school_audit_events_school_id_fkey FOREIGN KEY (school_id) REFERENCES public.schools(id);


--
-- Name: staff_attendance_recaps staff_attendance_recaps_staff_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff_attendance_recaps
    ADD CONSTRAINT staff_attendance_recaps_staff_id_fkey FOREIGN KEY (staff_id) REFERENCES public.staff(id) ON DELETE RESTRICT;


--
-- Name: staff_attendance_recaps staff_attendance_recaps_verified_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff_attendance_recaps
    ADD CONSTRAINT staff_attendance_recaps_verified_by_fkey FOREIGN KEY (verified_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: staff_attendances staff_attendances_corrected_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff_attendances
    ADD CONSTRAINT staff_attendances_corrected_by_fkey FOREIGN KEY (corrected_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: staff_attendances staff_attendances_masuk_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff_attendances
    ADD CONSTRAINT staff_attendances_masuk_session_id_fkey FOREIGN KEY (masuk_session_id) REFERENCES public.qr_sessions(id) ON DELETE SET NULL;


--
-- Name: staff_attendances staff_attendances_pulang_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff_attendances
    ADD CONSTRAINT staff_attendances_pulang_session_id_fkey FOREIGN KEY (pulang_session_id) REFERENCES public.qr_sessions(id) ON DELETE SET NULL;


--
-- Name: staff_attendances staff_attendances_staff_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff_attendances
    ADD CONSTRAINT staff_attendances_staff_id_fkey FOREIGN KEY (staff_id) REFERENCES public.staff(id) ON DELETE RESTRICT;


--
-- Name: staff staff_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.staff
    ADD CONSTRAINT staff_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: student_attendance_recaps student_attendance_recaps_class_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_attendance_recaps
    ADD CONSTRAINT student_attendance_recaps_class_id_fkey FOREIGN KEY (class_id) REFERENCES public.classes(id) ON DELETE RESTRICT;


--
-- Name: student_attendance_recaps student_attendance_recaps_student_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_attendance_recaps
    ADD CONSTRAINT student_attendance_recaps_student_id_fkey FOREIGN KEY (student_id) REFERENCES public.students(id) ON DELETE RESTRICT;


--
-- Name: student_attendance_recaps student_attendance_recaps_verified_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_attendance_recaps
    ADD CONSTRAINT student_attendance_recaps_verified_by_fkey FOREIGN KEY (verified_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: student_attendances student_attendances_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_attendances
    ADD CONSTRAINT student_attendances_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.attendance_sessions(id) ON DELETE CASCADE;


--
-- Name: student_attendances student_attendances_student_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_attendances
    ADD CONSTRAINT student_attendances_student_id_fkey FOREIGN KEY (student_id) REFERENCES public.students(id) ON DELETE RESTRICT;


--
-- Name: student_violations student_violations_incident_class_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_violations
    ADD CONSTRAINT student_violations_incident_class_id_fkey FOREIGN KEY (incident_class_id) REFERENCES public.classes(id) ON DELETE RESTRICT;


--
-- Name: student_violations student_violations_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_violations
    ADD CONSTRAINT student_violations_school_id_fkey FOREIGN KEY (school_id) REFERENCES public.schools(id) ON DELETE CASCADE;


--
-- Name: student_violations student_violations_student_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_violations
    ADD CONSTRAINT student_violations_student_id_fkey FOREIGN KEY (student_id) REFERENCES public.students(id) ON DELETE RESTRICT;


--
-- Name: student_violations student_violations_violation_type_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_violations
    ADD CONSTRAINT student_violations_violation_type_id_fkey FOREIGN KEY (violation_type_id) REFERENCES public.violation_types(id) ON DELETE RESTRICT;


--
-- Name: students students_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.students
    ADD CONSTRAINT students_school_id_fkey FOREIGN KEY (school_id) REFERENCES public.schools(id) ON DELETE RESTRICT;


--
-- Name: subjects subjects_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.subjects
    ADD CONSTRAINT subjects_school_id_fkey FOREIGN KEY (school_id) REFERENCES public.schools(id) ON DELETE CASCADE;


--
-- Name: summons_counters summons_counters_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.summons_counters
    ADD CONSTRAINT summons_counters_school_id_fkey FOREIGN KEY (school_id) REFERENCES public.schools(id) ON DELETE CASCADE;


--
-- Name: user_roles user_roles_role_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT user_roles_role_id_fkey FOREIGN KEY (role_id) REFERENCES public.roles(id) ON DELETE RESTRICT;


--
-- Name: user_roles user_roles_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT user_roles_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: users users_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_school_id_fkey FOREIGN KEY (school_id) REFERENCES public.schools(id) ON DELETE RESTRICT;


--
-- Name: violation_types violation_types_school_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.violation_types
    ADD CONSTRAINT violation_types_school_id_fkey FOREIGN KEY (school_id) REFERENCES public.schools(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--
```
---

---

## 10. Riwayat migrasi

22 migrasi dijalankan berurutan oleh `golang-migrate` (status di `schema_migrations`: `version = 22`, `dirty = false`).

| No | File | Isi |
|---|---|---|
| 1 | `000001_init_schema` | Skema awal: akun, peran, presensi, kedisiplinan |
| 2 | `000002_seed_reference_data` | Seed peran & jenis pelanggaran default |
| 3 | `000003_schools` | Batas tenant: tabel `schools` + kolom `school_id` |
| 4 | `000004_drop_kedisiplinan` | Menghapus skema kedisiplinan lama |
| 5 | `000005_discipline_schema` | Skema kedisiplinan (kelompok D-03) |
| 6 | `000006_qr_sessions_school_scope` | `qr_sessions` per sekolah |
| 7 | `000007_discipline_counseling_summons` | Tabel `counseling_records` & `parent_summons` |
| 8 | `000008_discipline_relationships` | Relasi FK modul kedisiplinan |
| 9 | `000009_auth_sessions` | `revoked_access_tokens`, `auth_version` |
| 10 | `000010_attendance_rosters_revisions` | `attendance_session_roster`, kolom `revision` |
| 11 | `000011_recap_source_revision` | View `student_recap_daily_source`/`student_recap_source_totals`, `source_revision` |
| 12 | `000012_school_time_zone` | Kolom `schools.time_zone` |
| 13 | `000013_violation_incident_class` | `student_violations.incident_class_id` |
| 14 | `000014_master_academic_scope` | `academic_years`/`classes`/`subjects` per sekolah |
| 15 | `000015_student_school_scope` | `students.school_id` + backfill kepemilikan |
| 16 | `000016_archive_demo_academic_periods` | Arsip tahun ajaran demo (`is_demo`) |
| 17 | `000017_dispensation_requests` | `dispensation_requests` + view `dispensation_metadata` |
| 18 | `000018_school_audit_log` | `school_audit_events` |
| 19 | `000019_staff_attendance_revision` | `staff_attendances.revision` |
| 20 | `000020_summons_numbering` | `summons_counters` + `parent_summons.nomor_surat` |
| 21 | `000021_counseling_revision` | `counseling_records.revision` |
| 22 | `000022_unique_homeroom_teacher` | Indeks unik wali kelas per tahun ajaran |

## 11. Data seed (kondisi lokal saat dump)

Seed aplikasi ada di `db/seed/` (bukan migrasi; tidak dijalankan pada database produksi).

| Tabel | Baris |
|---|---|
| `schools` | 1 |
| `users` | 17 |
| `roles` | 5 |
| `user_roles` | 17 |
| `staff` | 16 |
| `academic_years` | 1 |
| `classes` | 13 |
| `subjects` | 11 |
| `class_subjects` | 121 |
| `students` | 291 |
| `class_enrollments` | 291 |
| `holidays` | 4 |
| `violation_types` | 10 |
| `attendance_sessions` | 4 |
| `attendance_session_roster` | 54 |
| `student_attendances` | 24 |
| `school_audit_events` | 24 |
| `revoked_access_tokens` | 2 |
| `counseling_records`, `discipline_inspections`, `dispensation_requests`, `parent_summons`, `qr_sessions`, `staff_attendances`, `staff_attendance_recaps`, `student_attendance_recaps`, `student_violations`, `summons_counters` | 0 |

Skrip seed:

| File | Isi |
|---|---|
| `db/seed/master-students.sql` | 12 kelas (1A–6B), guru wali kelas `guru1a`–`guru6b` (password `guru123`), mapel, penugasan, 24 siswa/kelas |
| `db/seed/demo.sql`, `demo-roles.sql`, `demo-sd-classes.sql` | Akun demo & kelas SD |
| `db/seed/*.sql` (selain master-students): `attendance.sql`, `discipline.sql`, `dispensation.sql`, `master_academic.sql`, `master_people.sql`, `qr_attendance.sql`, `recap.sql`, `staff_attendance.sql`, `audit.sql`, `auth.sql` | Query/seed tambahan per modul |

## 12. Cara memuat ulang skema dari dokumen ini

```bash
# 1. Buat database & role
docker compose exec -T postgres psql -U app -d postgres \
  -c "CREATE DATABASE app OWNER app;"

# 2. Jalankan DDL dari bagian 9 (simpan dulu ke file)
psql "postgres://app:app@localhost:5432/app?sslmode=disable" -v ON_ERROR_STOP=1 -f schema.sql

# 3. (Opsional) Seed data master
psql "postgres://app:app@localhost:5432/app?sslmode=disable" -v ON_ERROR_STOP=1 -f db/seed/master-students.sql
```

Atau lewat jalur migrasi resmi:

```bash
make migrate-up   # golang-migrate menjalankan 22 file di db/migrations/
```
