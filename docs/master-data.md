# Master Data — ERD, API Contract, and Frontend Integration Guide

> Audience: backend engineers (schema + endpoints) and the frontend AI agent
> (types, forms, validation rules). Everything here is **the contract**; if the
> backend changes, this file changes in the same PR.

Branch: `ghal/feat-master-data`
Scope: Prioritas 1 (`academic_years`, `classes`, `staff`, `students`),
Prioritas 2 (`subjects`, `class_subjects`), Prioritas 3 (`holidays`,
`class_enrollments`) — all in **one** branch.

---

## 1. ERD

```mermaid
erDiagram
    schools ||--o{ users : "has accounts"
    schools ||--o{ academic_years : "owns periods"
    schools ||--o{ staff : "employs"
    users ||--o{ user_roles : "assigned"
    roles ||--o{ user_roles : "granted"
    users ||--o| staff : "staff account (optional)"

    academic_years ||--o{ classes : "contains"
    academic_years ||--o{ holidays : "calendar"
    staff ||--o{ classes : "wali_kelas"

    classes ||--o{ class_subjects : "teaches"
    subjects ||--o{ class_subjects : "taught in"
    staff ||--o{ class_subjects : "teacher"

    classes ||--o{ class_enrollments : "enrolls"
    students ||--o{ class_enrollments : "enrolled as"

    classes ||--o{ attendance_sessions : "records"
    students ||--o{ student_attendances : "attends"
    staff ||--o{ attendance_sessions : "recorded_by"
```

### Key relationships and rules

| Relation | Cardinality | Rule |
|---|---|---|
| `academic_years` → `classes` | 1 : N | Class belongs to one period |
| `academic_years.is_active` | 0..1 per school | **Unique partial index** `uq_academic_years_active (school_id) WHERE is_active` |
| `classes` → `class_enrollments` | 1 : N | Enrollment is the join table student↔class |
| `students` → `class_enrollments` | 1 : N | **Only one active enrollment per student** (`uq_class_enrollments_active` partial index) |
| `class_subjects` | M : N | `(class_id, subject_id)` unique; `teacher_id` must be an active staff |
| `staff.user_id` | 0..1 : 1 | Staff can exist without login; login required for `guru` role |
| `holidays` | unique `(academic_year_id, tanggal)` | Per-period holiday calendar |

### Field-level constraints (validation source of truth)

| Table | Field | Rule |
|---|---|---|
| `academic_years` | `nama` | varchar(20), e.g. `2026/2027`; unique per `(school_id, nama, semester)` |
| `academic_years` | `semester` | `ganjil` \| `genap` |
| `academic_years` | `tgl_selesai` | must be **>** `tgl_mulai` |
| `classes` | `tingkat` | 1–6 (SD) |
| `classes` | `nama_kelas` | unique per `(academic_year_id, nama_kelas)`, e.g. `1A` |
| `staff` | `nip` | unique, nullable |
| `staff` | `nama` | required |
| `students` | `nis`, `nisn` | unique, nullable |
| `students` | `jenis_kelamin` | `L` \| `P` |
| `students` | `nama` | required |
| `subjects` | `kode` | unique, uppercase, e.g. `MTK` |
| `class_subjects` | `(class_id, subject_id)` | unique |
| `holidays` | `jenis` | `nasional` \| `cuti_bersama` \| `sekolah` |
| `class_enrollments` | `status` | `aktif` \| `naik_kelas` \| `pindah` \| `lulus` \| `keluar` |

---

## 2. SQL DDL (existing + planned migration)

All tables below already exist in `000001_init_schema.up.sql` +
`000003_schools.up.sql`. The migration for this branch only adds **indexes,
missing school scoping, and seed-safe constraints** — no column renames, so the
frontend can build against the schema now.

```sql
-- Existing (000001) — academic_years
CREATE TABLE academic_years (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    nama        VARCHAR(20) NOT NULL,
    semester    VARCHAR(10) NOT NULL,
    tgl_mulai   DATE        NOT NULL,
    tgl_selesai DATE        NOT NULL,
    is_active   BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_academic_years_semester CHECK (semester IN ('ganjil', 'genap')),
    CONSTRAINT chk_academic_years_tanggal  CHECK (tgl_selesai > tgl_mulai)
);
-- Existing (000003) — tenancy
ALTER TABLE academic_years ADD COLUMN school_id BIGINT NOT NULL REFERENCES schools(id);
CREATE UNIQUE INDEX uq_academic_years_active ON academic_years (school_id) WHERE is_active;

-- Existing (000001) — classes / subjects / staff / students / joins
CREATE TABLE classes (... tingkat SMALLINT CHECK (tingkat BETWEEN 1 AND 6), ...);
CREATE TABLE subjects (... kode VARCHAR(20) UNIQUE, ...);
CREATE TABLE staff (... nip VARCHAR(30) UNIQUE, ...);
CREATE TABLE students (... nis VARCHAR(20) UNIQUE, nisn VARCHAR(20) UNIQUE,
                       jenis_kelamin CHAR(1) CHECK (jenis_kelamin IN ('L','P')), ...);
CREATE TABLE class_subjects (... UNIQUE (class_id, subject_id), ...);
CREATE TABLE class_enrollments (... UNIQUE (class_id, student_id),
                                 CHECK (status IN (...)), ...);
CREATE UNIQUE INDEX uq_class_enrollments_active ON class_enrollments (student_id) WHERE status = 'aktif';
CREATE TABLE holidays (... UNIQUE (academic_year_id, tanggal), ...);
```

New in this branch: `000009_master_data.up.sql` — adds covering indexes used by
the master-data list queries and the `updated_at` columns used by optimistic
forms. See the file itself for the exact statements.

---

## 3. API Contract

All endpoints are **Bearer** authenticated, scoped to `school_id` from the JWT,
and use the standard envelope:

```json
{ "data": <T>, "meta": { "request_id": "..." } }
```

Errors:

```json
{ "error": { "code": "invalid_request", "message": "...", "request_id": "..." } }
```

| HTTP | `error.code` | When |
|---|---|---|
| 400 | `invalid_id` | path id is not a positive integer |
| 401 | `unauthorized` | missing/expired token |
| 403 | `forbidden` | role not allowed, or cross-school access |
| 404 | `not_found` | id does not exist in this school |
| 409 | `conflict` | unique violation (NIS, NIP, kode, nama kelas, active year) |
| 422 | `invalid_request` | body validation failed (see `message`) |

Roles: **read** = `guru`, `tu`, `admin`; **write** = `tu`, `admin`.

### 3.1 Academic years — `/v1/master/academic-years`

| Method | Path | Roles | Purpose |
|---|---|---|---|
| GET | `/v1/master/academic-years` | read | list, ordered `is_active DESC, tgl_mulai DESC` |
| GET | `/v1/master/academic-years/:id` | read | detail |
| POST | `/v1/master/academic-years` | write | create |
| PUT | `/v1/master/academic-years/:id` | write | update |
| PATCH | `/v1/master/academic-years/:id/activate` | write | make this the only active period |

```jsonc
// AcademicYear
{
  "id": 1,
  "nama": "2026/2027",
  "semester": "ganjil",          // "ganjil" | "genap"
  "tgl_mulai": "2026-07-01",     // YYYY-MM-DD
  "tgl_selesai": "2026-12-31",
  "is_active": true,
  "jumlah_kelas": 6,             // read-only, derived
  "created_at": "2026-06-01T00:00:00Z",
  "updated_at": "2026-06-01T00:00:00Z"
}
```

Create/update body (all required unless noted):
```json
{ "nama": "2027/2028", "semester": "ganjil",
  "tgl_mulai": "2027-07-01", "tgl_selesai": "2027-12-31",
  "is_active": false }
```

Rules the frontend must mirror:
- Only **one** `is_active: true` per school. Sending `is_active: true` on create/update
  deactivates the previous one inside the same transaction (no 409).
- `tgl_selesai` must be after `tgl_mulai` → otherwise `422`.
- Deleting a period that still has classes → `409 conflict`.

### 3.2 Classes — `/v1/master/classes`

| Method | Path | Roles | Purpose |
|---|---|---|---|
| GET | `/v1/master/classes?academic_year_id=&tingkat=` | read | list (filters optional) |
| GET | `/v1/master/classes/:id` | read | detail incl. roster count |
| POST | `/v1/master/classes` | write | create |
| PUT | `/v1/master/classes/:id` | write | update |
| DELETE | `/v1/master/classes/:id` | write | soft delete (`is_active = false`) |

```jsonc
// Class
{
  "id": 1,
  "academic_year_id": 1,
  "academic_year": "2026/2027",
  "wali_kelas_id": 1,            // nullable
  "wali_kelas": "Ibu Sari",      // nullable, read-only join
  "nama_kelas": "1A",
  "tingkat": 1,                  // 1..6
  "is_active": true,
  "jumlah_siswa": 28,            // read-only, active enrollments
  "created_at": "...", "updated_at": "..."
}
```

Body: `{ "academic_year_id": 1, "wali_kelas_id": 1, "nama_kelas": "1A", "tingkat": 1, "is_active": true }`
- `(academic_year_id, nama_kelas)` duplicate → `409`.
- `wali_kelas_id` must be an active staff of the same school → `422`.

### 3.3 Staff (guru/pegawai) — `/v1/master/staff`

| Method | Path | Roles | Purpose |
|---|---|---|---|
| GET | `/v1/master/staff?q=&jabatan=&is_active=` | read | search by name/NIP |
| GET | `/v1/master/staff/:id` | read | detail |
| POST | `/v1/master/staff` | write | create |
| PUT | `/v1/master/staff/:id` | write | update |
| DELETE | `/v1/master/staff/:id` | write | soft delete (`is_active = false`) |
| POST | `/v1/master/staff/:id/account` | write | link/create login account (role `guru`) |

```jsonc
// Staff
{
  "id": 1,
  "user_id": 1,                  // nullable: staff without login
  "username": "guru1",           // nullable, read-only
  "nip": "19800101",             // nullable, unique
  "nama": "Ibu Sari",
  "jabatan": "Guru Kelas 1A",    // nullable
  "no_hp": "081200000001",       // nullable
  "is_active": true,
  "created_at": "...", "updated_at": "..."
}
```

Body: `{ "nip": "...", "nama": "...", "jabatan": "...", "no_hp": "...", "is_active": true }`
- Duplicate `nip` → `409`.
- Deleting a staff who is `wali_kelas` or a `class_subjects.teacher_id` → `409`.

Account endpoint body: `{ "username": "guru2", "password": "min 8 chars" }`
→ returns `{ "id": 2, "user_id": 9, "username": "guru2" }`. Duplicate username → `409`.

### 3.4 Students — `/v1/master/students`

| Method | Path | Roles | Purpose |
|---|---|---|---|
| GET | `/v1/master/students?q=&class_id=&is_active=&page=&limit=` | read | paginated search |
| GET | `/v1/master/students/:id` | read | detail incl. active enrollment |
| POST | `/v1/master/students` | write | create (optionally enroll) |
| PUT | `/v1/master/students/:id` | write | update |
| DELETE | `/v1/master/students/:id` | write | soft delete (`is_active = false`) |
| POST | `/v1/master/students/:id/enroll` | write | enroll to a class (auto-closes previous) |
| POST | `/v1/master/students/import` | write | bulk CSV/JSON import (see 3.7) |

```jsonc
// Student
{
  "id": 1,
  "nis": "0001",                 // nullable, unique
  "nisn": "0012345678",          // nullable, unique
  "nama": "Aisyah Putri",
  "jenis_kelamin": "P",          // "L" | "P"
  "no_hp_ortu": "0812...",       // nullable
  "is_active": true,
  "class_id": 1,                 // nullable, current active enrollment
  "nama_kelas": "1A",            // nullable, read-only
  "created_at": "...", "updated_at": "..."
}
```

Paginated list response:
```jsonc
{ "data": [ /* Student[] */ ],
  "meta": { "request_id": "...", "page": 1, "limit": 25, "total": 312 } }
```

Body: `{ "nis": "...", "nisn": "...", "nama": "...", "jenis_kelamin": "P",
         "no_hp_ortu": "...", "is_active": true, "class_id": 1 }`
- `class_id` optional; when present the student is enrolled atomically.
- Duplicate `nis`/`nisn` → `409` with `message` naming the field.

### 3.5 Subjects — `/v1/master/subjects`

| Method | Path | Roles | Purpose |
|---|---|---|---|
| GET | `/v1/master/subjects?q=&is_active=` | read | list |
| GET | `/v1/master/subjects/:id` | read | detail |
| POST | `/v1/master/subjects` | write | create |
| PUT | `/v1/master/subjects/:id` | write | update |
| DELETE | `/v1/master/subjects/:id` | write | soft delete |

```jsonc
{ "id": 1, "kode": "MTK", "nama": "Matematika", "is_active": true,
  "created_at": "...", "updated_at": "..." }
```
- `kode` unique (case-insensitive: backend upper-cases it) → `409`.
- Delete blocked when referenced by `class_subjects` → `409`.

### 3.6 Class subjects (penugasan guru) — `/v1/master/class-subjects`

| Method | Path | Roles | Purpose |
|---|---|---|---|
| GET | `/v1/master/class-subjects?class_id=&teacher_id=` | read | list |
| POST | `/v1/master/class-subjects` | write | assign teacher to class+subject |
| DELETE | `/v1/master/class-subjects/:id` | write | unassign |

```jsonc
{ "id": 1, "class_id": 1, "nama_kelas": "1A", "subject_id": 1,
  "kode_mapel": "MTK", "nama_mapel": "Matematika",
  "teacher_id": 1, "nama_guru": "Ibu Sari", "created_at": "..." }
```
- `(class_id, subject_id)` duplicate → `409` (reassign via DELETE + POST, or PUT).
- `teacher_id` must be active staff → `422`.

### 3.7 Holidays — `/v1/master/holidays`

| Method | Path | Roles | Purpose |
|---|---|---|---|
| GET | `/v1/master/holidays?academic_year_id=&bulan=&tahun=` | read | list |
| POST | `/v1/master/holidays` | write | create |
| PUT | `/v1/master/holidays/:id` | write | update |
| DELETE | `/v1/master/holidays/:id` | write | delete (hard delete, no history) |

```jsonc
{ "id": 1, "academic_year_id": 1, "tanggal": "2026-08-17",
  "keterangan": "HUT Kemerdekaan RI",
  "jenis": "nasional",           // "nasional" | "cuti_bersama" | "sekolah"
  "created_at": "..." }
```
- Duplicate `(academic_year_id, tanggal)` → `409`.
- Used by the staff-recap workday calculation; a missing holiday counts as a workday.

### 3.8 Enrollments — `/v1/master/enrollments`

| Method | Path | Roles | Purpose |
|---|---|---|---|
| GET | `/v1/master/enrollments?class_id=&student_id=&status=` | read | list |
| POST | `/v1/master/enrollments` | write | enroll (closes previous `aktif`) |
| PATCH | `/v1/master/enrollments/:id` | write | change status (`naik_kelas`, `pindah`, `lulus`, `keluar`) |

```jsonc
{ "id": 1, "class_id": 1, "student_id": 1, "nama_siswa": "Aisyah Putri",
  "nama_kelas": "1A", "status": "aktif", "tgl_masuk": "2026-07-01",
  "created_at": "..." }
```

### 3.9 Bulk import — `POST /v1/master/students/import`

Accepts JSON (frontend parses CSV/XLSX to JSON first):
```jsonc
{
  "dry_run": true,                 // true = validate only, no writes
  "students": [
    { "nis": "0001", "nama": "Aisyah Putri", "jenis_kelamin": "P",
      "nama_kelas": "1A" }        // nama_kelas resolved per active year
  ]
}
```
Response:
```jsonc
{ "data": { "total": 2, "valid": 1, "inserted": 0, "skipped": 1,
  "errors": [ { "row": 2, "nis": "0002", "message": "nis already exists" } ] } }
```
Import is all-or-nothing per row; `dry_run` lets the UI preview errors first.

---

## 4. Frontend TypeScript types

Drop-in for `src/types/master-data.ts`:

```ts
export type Semester = 'ganjil' | 'genap';
export type JenisKelamin = 'L' | 'P';
export type HolidayJenis = 'nasional' | 'cuti_bersama' | 'sekolah';
export type EnrollmentStatus = 'aktif' | 'naik_kelas' | 'pindah' | 'lulus' | 'keluar';

export interface AcademicYear {
  id: number;
  nama: string;
  semester: Semester;
  tgl_mulai: string;      // YYYY-MM-DD
  tgl_selesai: string;    // YYYY-MM-DD
  is_active: boolean;
  jumlah_kelas: number;
  created_at: string;
  updated_at: string;
}

export interface ClassRoom {
  id: number;
  academic_year_id: number;
  academic_year: string;
  wali_kelas_id: number | null;
  wali_kelas: string | null;
  nama_kelas: string;
  tingkat: 1 | 2 | 3 | 4 | 5 | 6;
  is_active: boolean;
  jumlah_siswa: number;
  created_at: string;
  updated_at: string;
}

export interface Staff {
  id: number;
  user_id: number | null;
  username: string | null;
  nip: string | null;
  nama: string;
  jabatan: string | null;
  no_hp: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface Student {
  id: number;
  nis: string | null;
  nisn: string | null;
  nama: string;
  jenis_kelamin: JenisKelamin;
  no_hp_ortu: string | null;
  is_active: boolean;
  class_id: number | null;
  nama_kelas: string | null;
  created_at: string;
  updated_at: string;
}

export interface Subject {
  id: number;
  kode: string;
  nama: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface ClassSubject {
  id: number;
  class_id: number;
  nama_kelas: string;
  subject_id: number;
  kode_mapel: string;
  nama_mapel: string;
  teacher_id: number;
  nama_guru: string;
  created_at: string;
}

export interface Holiday {
  id: number;
  academic_year_id: number;
  tanggal: string;
  keterangan: string;
  jenis: HolidayJenis;
  created_at: string;
}

export interface Enrollment {
  id: number;
  class_id: number;
  student_id: number;
  nama_siswa: string;
  nama_kelas: string;
  status: EnrollmentStatus;
  tgl_masuk: string;
  created_at: string;
}
```

List envelope helper (existing pattern):
```ts
export interface ApiEnvelope<T> { data: T; meta: { request_id: string } }
export interface ApiPaged<T> {
  data: T[];
  meta: { request_id: string; page: number; limit: number; total: number };
}
```

---

## 5. UI screens the frontend can build now

| Screen | Endpoints | Notes |
|---|---|---|
| Tahun Ajaran | `/master/academic-years` | Table + "Aktifkan" action; active row gets a badge and a lock icon on delete |
| Kelas | `/master/classes` | Filter by academic year + tingkat; inline wali kelas picker from `/master/staff?is_active=true` |
| Guru & Pegawai | `/master/staff` | Search box; "Buat akun" button calls `POST /:id/account` |
| Siswa | `/master/students` | Server-side pagination; class filter; import wizard uses `dry_run` first |
| Mata Pelajaran | `/master/subjects` | Simple CRUD, kode auto-uppercase |
| Penugasan Guru | `/master/class-subjects` | Matrix view: rows = classes, columns = subjects, cell = teacher select |
| Hari Libur | `/master/holidays` | Calendar view per academic year |
| Enrollment | `/master/enrollments` | Drawer from the student detail page |

---

## 6. Notes for the frontend AI

1. **Never hardcode `school_id`** — it comes from the JWT claim; the API scopes automatically.
2. **Dates are `YYYY-MM-DD` strings**, not ISO timestamps, for `tgl_mulai`,
   `tgl_selesai`, `tanggal`, `tgl_masuk`. `created_at`/`updated_at` are RFC3339.
3. **`is_active: true` on an academic year is a transaction**, not a flag flip — after
   `POST/PUT` with `is_active: true`, refetch the list because the previous row flips to `false`.
4. **Deletes are soft** except holidays. Show a confirmation; list endpoints accept
   `?is_active=false` to reveal archived rows.
5. **`409 conflict`** is the expected duplicate path — map it to a field-level error
   using the `message` (it names the offending field), do not show a generic toast.
6. **`422 invalid_request`** is validation — mirror the same rules client-side for a
   better UX, but keep server errors visible.
7. **Pagination** only applies to `/master/students`; other lists are small enough to
   load whole. Use `q` for search, not client-side filtering.
8. **`jumlah_siswa` / `jumlah_kelas` are read-only**; never send them back in a body.
