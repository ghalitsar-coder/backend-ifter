# Backend Skeleton

A production-oriented Go API skeleton: layered structure, explicit SQL, JWT
auth, structured logging, metrics, health checks, graceful shutdown, and CI
gates wired from day one.

It is intentionally small. Every file exists to demonstrate a rule the team
should keep, not to guess at future features. The reference `item` module was
replaced by the `attendance` module (student attendance).

## Stack

| Concern | Choice |
|---|---|
| Language | Go 1.26 |
| HTTP | Gin |
| Config | Viper (YAML + `APP_*` env overrides) |
| Database | PostgreSQL + `pgx/v5` |
| Queries | `sqlc` (typed, generated) |
| Migrations | `golang-migrate` (versioned up/down) |
| Auth | JWT HS256, roles + school claims, middleware + RBAC |
| Logging | `log/slog` (JSON in production) |
| Metrics | Prometheus (`/metrics`) |
| Lint / CI | golangci-lint v2, GitHub Actions |

## Layout

```
cmd/
  api/                  # service entrypoint (signal handling only)
  token/                # local dev token minting
internal/
  app/                  # composition root, HTTP server, graceful shutdown
  auth/                 # JWT issue/parse, login and session lifecycle
  config/               # typed config + validation
  db/                   # sqlc-generated code (do not edit)
  attendance/           # student attendance: types, repository, service
  platform/
    database/           # pgx pool, transactions, error mapping
    logger/             # slog construction
    metrics/            # Prometheus registry, DB pool collector
  transport/http/
    response/           # single response envelope
    middleware/         # request-id, auth, RBAC, CORS, rate limit, metrics, recovery
    router.go           # route table and middleware wiring
    attendance.go       # handler for student attendance and the class list
    auth.go             # login and session handlers
db/
  migrations/           # versioned schema migrations
  query/                # sqlc queries
docs/
  architecture.md       # dependency rules and request lifecycle
configs/config.example.yaml
deployments/Dockerfile
compose.yaml
```

Dependency rule: `transport -> service -> repository -> database`. Dependencies
never point the other way. Handlers contain no business logic; services contain
no HTTP or SQL details.

## Quick start

```bash
cp .env.example .env
printf '\nAPP_AUTH_JWT_SECRET=%s\n' "$(openssl rand -hex 32)" >> .env
make dev
```

`make dev` starts Postgres, waits until it accepts connections, applies
migrations and runs the API. Use `make seed-demo` only for an explicit local demo. Safe to re-run. Optional
volume fixtures stay manual:

```bash
docker compose exec -T postgres psql -U app -d app < db/seed/dev-volume.sql
```

Sign in with the seeded guru (`db/seed/demo.sql` stores the password
`guru123`) and record attendance:

```bash
TOKEN="$(curl -s -X POST localhost:8080/v1/auth/login -H 'Content-Type: application/json' \
  -d '{"username":"guru1","password":"guru123"}' | jq -r .data.token)"
curl -s localhost:8080/v1/classes -H "Authorization: Bearer $TOKEN"
curl -s -X POST localhost:8080/v1/attendance-sessions \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"class_id":1,"tanggal":"2026-10-24"}'
curl -s -X PUT localhost:8080/v1/attendance-sessions/1/attendances \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"attendances":[{"student_id":1,"status":"hadir","revision":0},{"student_id":2,"status":"sakit","keterangan":"demam","revision":0}]}'
curl -s localhost:8080/v1/attendance-sessions/1 -H "Authorization: Bearer $TOKEN"
```

`make token LOGIN=guru1` mints a local development token for an active account
using its stored school and roles. The tool requires `APP_APP_ENV=development`.

Full stack in containers (runs migrations first):

```bash
docker compose up --build
```

## Configuration

Resolution order: `APP_*` environment variables override `configs/config.yaml`.
Set `CONFIG_FILE=/path/to/file.yaml` to load a file from elsewhere.

| Variable | Default | Notes |
|---|---|---|
| `APP_APP_ENV` | `development` | `development`, `staging`, `production` |
| `APP_HTTP_PORT` | `8080` | |
| `APP_HTTP_ALLOWED_ORIGINS` | empty | YAML list; empty means same-origin only |
| `APP_HTTP_TRUSTED_PROXIES` | empty | Only IPs or CIDRs of ingress that sanitizes `X-Forwarded-For` |
| `APP_HTTP_RATE_LIMIT_REQUESTS` / `APP_HTTP_RATE_LIMIT_WINDOW` | `120` / `1m` | Each account and each public route receive independent budgets |
| `APP_DB_HOST` / `APP_DB_PORT` | `localhost` / `5432` | |
| `APP_DB_USER` / `APP_DB_PASSWORD` / `APP_DB_NAME` | `app` / empty / `app` | Password is required in production |
| `APP_DB_MAX_CONNS` | `10` | Pool size per instance |
| `APP_LOG_LEVEL` / `APP_LOG_FORMAT` | `info` / `json` | `debug`, `info`, `warn`, `error` |
| `APP_AUTH_JWT_SECRET` | none | Required, at least 32 characters, no default on purpose |
| `APP_AUTH_ACCESS_TOKEN_TTL` | `15m` | Accepted range `1s` to `12h`. The browser uses the expiry returned by the backend. |

The service refuses to start on invalid configuration. That is deliberate: a
misconfigured secret or port should fail at deploy time, not on the first
request.

### Account recovery

An operator with database access first verifies the requester's identity and
school. From a terminal with the API configuration available, run

```bash
go run ./cmd/reset-password -npsn 20501234 -username admin@smpn1sleman.sch.id
```

Enter and confirm the account's new password at the hidden prompts. The
command scopes the reset to the specified school and active account. A
successful reset invalidates all earlier tokens for that account. Keep the
password out of command arguments, logs, and support records.

## API

All responses use one envelope:

```json
{"data": {"id": "..."}, "meta": {"request_id": "..."}}
{"error": {"code": "not_found", "message": "route not found", "request_id": "..."}}
```

| Method | Path | Auth | Purpose |
|---|---|---|---|
| GET | `/healthz` | none | Liveness |
| GET | `/readyz` | none | Readiness (pings the database) |
| GET | `/metrics` | none | Prometheus metrics |
| GET | `/` | none | Service metadata |
| GET | `/v1/version` | none | Build version |
| POST | `/v1/auth/login` | none | Exchange username/password for an access token (`guru1` / `guru123` in the demo seed) |
| GET | `/v1/auth/session` | Bearer | Validate the session and return its current roles |
| POST | `/v1/auth/logout` | Bearer | Revoke the current token until expiry and return `200` with `data.revoked: true` |
| GET | `/v1/classes` | Bearer | Active-period classes scoped to the school and, for teachers, to their assignments |
| GET | `/v1/attendance-sessions/:id` | Bearer + assigned `guru` or school `tu`/`admin`/`kepala_sekolah` | Captured roster, saved statuses, and per-row revisions |
| POST | `/v1/attendance-sessions` | Bearer + assigned `guru` | Create in the class's academic period, or return the existing session for the class/date/subject |
| PUT | `/v1/attendance-sessions/:id/attendances` | Bearer + assigned `guru` | Save changed rows with their displayed revision (`0` for unrecorded). Any stale row rejects the batch with `409 attendance_conflict`. |
| POST | `/v1/attendance-sessions/:id/lock` | Bearer + assigned `guru` | Finalize a complete session. Verified monthly recaps freeze source writes for that class and month. |
| POST | `/v1/recaps/students` | Bearer + `tu`/`admin` | Generate or refresh monthly student recap drafts; JSON body: `{"bulan":10,"tahun":2026}` |
| GET | `/v1/recaps/students?bulan=10&tahun=2026` | Bearer + `tu`/`admin`/`kepala_sekolah` or assigned `guru` | Live monthly totals for drafts and saved totals for locked rows |
| GET | `/v1/recaps/students/:id/daily` | Bearer + `tu`/`admin`/`kepala_sekolah` or assigned `guru` | Daily roster records scoped by month, year, and optional class and class subject |
| POST | `/v1/recaps/students/:id/verify` | Bearer + `tu`/`admin` | Lock a completed period using the reviewed `{"revision":"<source_revision>"}` |
| POST | `/v1/recaps/staff` | Bearer + `tu`/`admin` | Generate or refresh monthly staff recap drafts; JSON body: `{"bulan":10,"tahun":2026}` |
| GET | `/v1/recaps/staff?bulan=10&tahun=2026` | Bearer + `tu`/`admin`/`kepala_sekolah` | List school-scoped monthly staff attendance recaps |
| POST | `/v1/recaps/staff/:id/verify` | Bearer + `tu`/`admin` | Lock a completed period using the reviewed source revision |
| POST | `/v1/staff/qr-sessions` | Bearer + `tu` | Create a staff check-in/out QR session; body includes `tanggal`, `tipe_sesi` (`masuk`/`pulang`), `jam_buka`, `jam_tutup`, optional `batas_terlambat`, and optional `rotasi_detik` (default 30; `0` disables rotation) |
| GET | `/v1/staff/qr-sessions/active` | Bearer + `tu` | Restore the school's running session or next scheduled session; returns `data: null` when none remains open |
| GET | `/v1/staff/qr-sessions/time-zone` | Bearer + `tu` | Read the school's configured IANA time zone |
| GET | `/v1/staff/qr-sessions/:id/code` | Bearer + `tu` | Get current signed rotating QR payload and PNG data URI while the session is open |
| POST | `/v1/staff/attendance/scan` | Bearer + active staff account | Record check-in/out from `{"payload":"..."}`; one check-in per staff per date |
| POST | `/v1/staff/qr-sessions/:id/close` | Bearer + `tu` | Close a QR session immediately |
| GET | `/v1/admin/ping` | Bearer + `admin` role | RBAC example |

Student recap totals use the captured roster of each scheduled daily class
session. Subject sessions are counted separately in their own daily detail.
Open daily sessions are reported as unconfirmed until finalized. Dates with
no scheduled session have no attendance result. Staff recap totals use the
same elapsed weekdays and school holidays for both the numerator and
denominator. Missing statuses appear separately from recorded absences.

Verification compares the reviewed revision with the current source within
the transaction. A stale revision or an unready period returns
`409 recap_stale`. Student verification also requires all daily sessions
in that class and month to be finalized.

QR session secrets stay in the database and are not returned by the API. QR
payload signatures rotate at the configured interval; scan requests must use an
authenticated active staff account from the same school. Check-out requires a
prior check-in. QR dates, opening hours, and lateness use the school's
`schools.time_zone` value, which defaults to `Asia/Jakarta`. The field accepts
IANA identifiers such as `Asia/Makassar` and `Asia/Jayapura`.

## School master data onboarding

This installation serves **SD Islam Bakti Asih**. Sign in with the school's
existing administrator account and open **Master Data**. Create an academic
period and its classes, then enroll students and create staff accounts.
Assign homeroom and subject teachers to their classes. Add holidays to the
corresponding academic period so staff recaps use the school calendar.

The `/v1/master-data` endpoints require an authenticated `admin` account.
The API reads the school from the authenticated session. New staff accounts
can be provisioned as `guru`, `tu`, `kepala_sekolah`, or `kesiswaan`.
The initial password must be 12Ã¢â‚¬â€œ72 bytes and is stored as a bcrypt hash.

| Method | Path under `/v1/master-data` | Purpose |
| --- | --- | --- |
| GET | `/` | Read the school's saved setup |
| POST | `/academic-years` | Add a period. The school's first period becomes active. |
| PUT | `/academic-years/:id/active` | Select the active academic period |
| POST | `/classes` | Add a class to a period |
| PUT | `/classes/:id/homeroom` | Set or clear the homeroom teacher |
| POST | `/students` | Create a student and enrollment together |
| PUT | `/students/:id/enrollment` | Move enrollment using the class shown when editing |
| POST | `/staff` | Create a staff account and save its roles |
| POST | `/subjects` | Add a subject for the school |
| PUT | `/classes/:id/subjects/:subject_id` | Set the teacher for the class and subject |
| POST | `/holidays` | Add a school calendar date |

Creating a duplicate record returns `409`. Repeating the same activation,
enrollment, or assignment leaves the saved relation in place. Existing
attendance rosters retain their original student membership.

## Adding a module

1. Add `db/migrations/NNNNNN_name.up.sql` and `.down.sql`. Never edit an applied
   migration.
2. Write queries in `db/query/` and run `make sqlc`.
3. Add `internal/<module>/types.go`, `service.go`, `repository.go`. The service
   validates input and returns domain errors; the repository maps rows to domain
   types.
4. Add a handler in `internal/transport/http/`, translating HTTP errors only.
5. Wire the repository and service in `internal/app/app.go`, then register routes
   in `internal/transport/http/router.go`.
6. Add a service unit test with a fake repository and an integration test guarded
   by `TEST_DATABASE_URL`.

## Quality gates

```bash
make check             # gofmt check, go vet, tests, build
make lint              # golangci-lint (make tools installs it)
make test-integration  # needs Postgres + make migrate-up
```

CI runs format, vet, migrations, tests, build, `govulncheck`, and golangci-lint
on every push to `main` and on pull requests. Generated code from `sqlc` is
committed so builds do not need the generator.

## Design decisions and limits

- **No ORM.** SQL is explicit and typed via `sqlc`; parameters are always bound,
  never concatenated.
- **Access tokens expire at the configured TTL.** Protected requests check
  account status, tenant, role grants, and logout revocations in PostgreSQL.
  Password changes, account status changes, and removal of role grants
  invalidate earlier tokens. Deploying migration `000009` requires signing in
  again because earlier tokens carry no account version.
- **Rate limits are per process.** Authenticated routes share a budget per
  school and account, independent of the BFF's address. Login uses a separate
  client-IP budget. When all public requests arrive from the
  same BFF with no trusted ingress IP information, the public budget applies to
  that peer. Only trust ingress that sanitizes `X-Forwarded-For`.
- **Metrics are unauthenticated.** Scrape them over the private network or block
  `/metrics` at the reverse proxy.
- **TLS terminates at the proxy.** The app speaks plain HTTP inside the cluster.
- **Migrations are a separate step.** The app never mutates the schema on boot;
  `compose.yaml` runs a one-shot migrate service.
- **Student attendance scope.** Sessions, per-student statuses, roster reads, and
  locking are implemented. TU/admin can generate, list, and verify monthly
  `student_attendance_recaps` and `staff_attendance_recaps` snapshots.
- **Attendance identity.** The JWT subject is the numeric `users.id`; it is
  resolved to `staff.user_id`. `tu`/`admin` may record for any class, `guru` only
  for classes they teach or are wali kelas of.
- **Tenant scoping.** Every access token carries `school_id`. Class, session, and
  roster queries filter on the school of the active academic year, so an ID from
  another tenant behaves like a missing one (`404`, or `403` for a session
  write).
- **Demo login.** `db/seed/demo.sql` stores `guru123` for `guru1`/`tu1`, and
  `db/seed/demo-roles.sql` adds `kepsek1` (`kepala_sekolah`) and `kesiswaan1`
  (`kesiswaan`) to the same school. The seeded school uses NPSN `00000000`.
  These are fixtures, not a bootstrap path.

### Audit and restore

School administrators can open **Audit Log** from the dashboard. The log records
authenticated API write attempts with the account, request ID, route, resource ID
when present, and HTTP outcome. An interrupted request can remain pending.
Entries start when migration 000018 and the new API are running.

Run `make test-restore` to check a snapshot of the local application database.
The drill restores into a new temporary PostgreSQL database and compares table
contents and sequence values with the archive. It removes the temporary database
after the comparison and exits with a failure status on a restore or data mismatch.

### Operational workflows

| Dashboard | Role | Operation |
| --- | --- | --- |
| Surat izin dan sakit siswa | Assigned homeroom teacher | Upload the parent's PDF, JPG, or PNG (up to 512 KiB) for a student in the teacher's active homeroom. The letter immediately appears as approved for the covered dates. |
| Pending letters from the former TU workflow | Assigned homeroom teacher | Review the existing attachment and approve or reject it. Rejection requires a reason. |
| Status Staf Manual | TU | Record a daily staff attendance status for an unlocked month. |
| Riwayat Presensi Saya | Guru | Read the signed-in teacher's staff attendance by month. |
| Rekap | Authorized report reader | Download a CSV of the filtered report. |
| Master Data, Staf | Admin | Reset a school staff account's password. Existing sessions are revoked. |

Letter decisions and student attendance are separate records. The teacher
uses approved letters as evidence when recording attendance. A letter can be
submitted before an attendance session exists.
