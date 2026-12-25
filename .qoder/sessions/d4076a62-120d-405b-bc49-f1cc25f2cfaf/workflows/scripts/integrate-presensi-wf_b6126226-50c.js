export const meta = {
  name: ' integrate-presensi',
  description: 'Wire the Go attendance API to the Next.js /presensi screen: backend login + classes endpoints, frontend transport layer, then workspace wiring and gates',
  phases: [
    { title: 'Foundation', detail: 'backend endpoints and frontend transport, in parallel across two repos' },
    { title: 'Wiring', detail: 'PresensiWorkspace driven by real data + sign-in gate' },
    { title: 'Gate', detail: 'go check and next typecheck/lint/vitest' },
  ],
}

const BACKEND = '/home/ghalytsar/MyWorks/apps/backend-ifter'
const FRONTEND = '/home/ghalytsar/orca/frontend-ifter'

const CONTRACT = `
=== FROZEN INTEGRATION CONTRACT (both repos build against this exact shape; do not deviate) ===

BACKEND REPO: ${BACKEND}  (Go 1.26, gin, pgx, sqlc, golang-migrate. Branch ghal/feat-attendance, already checked out. API on http://localhost:8080)
FRONTEND REPO: ${FRONTEND}  (Next.js 16 app router, TanStack Query v5 already mounted via src/components/QueryProvider.tsx, next-intl, shadcn/ui. Branch ghal/feat-presensi-stitch, already checked out. Dev server on :3000)

Existing backend behaviour (READ IT, DO NOT REDESIGN):
- Response envelope for EVERY endpoint: { "data": <payload>, "meta": { "request_id": "..." }, "error": { "code", "message", "request_id" } } — internal/transport/http/response/response.go
- Auth middleware: Authorization: Bearer <HS256 JWT>; claims = { roles: string[], sub, iss, aud, exp }; sub MUST parse to a positive int64 = users.id. internal/auth/token.go + internal/transport/http/middleware/auth.go
- RBAC: writes need role guru|tu|admin. attendance.Actor{UserID, Manage} where Manage = role tu or admin.
- Attendance endpoints ALREADY EXIST: POST /v1/attendance-sessions {class_id, class_subject_id?, tanggal:"YYYY-MM-DD"} -> 201 Session; GET /v1/attendance-sessions/:id -> SessionDetail {session, attendances[]}; PUT /v1/attendance-sessions/:id/attendances {attendances:[{student_id,status,keterangan}]} -> SessionDetail; POST /v1/attendance-sessions/:id/lock -> Session.
- Session JSON: {id, class_id, class_subject_id (nullable), recorded_by, tanggal "YYYY-MM-DD", is_locked, created_at RFC3339}
- Attendance JSON row: {student_id int64, nis string|null, nama string, status string|null, keterangan string|null}. status is null until recorded; valid statuses are exactly hadir|sakit|izin|alpa. GET returns the class's ACTIVE roster left-joined with saved statuses, ordered by nama — the frontend does NOT need a separate roster endpoint.

NEW BACKEND ENDPOINTS TO BUILD (exactly these two, nothing more):
1. POST /v1/auth/login — PUBLIC (inside the /v1 group so body-limit + rate-limit apply, but NOT inside the secured/authenticated group).
   request  { "username": "guru1", "password": "guru123" }
   200 data { "token": "<HS256 jwt>", "expires_at": "<RFC3339>", "user_id": 1, "username": "guru1", "nama": "Ibu Sari", "roles": ["guru"] }
   - Verify users.password_hash with golang.org/x/crypto/bcrypt (already an indirect dep; promote with go mod tidy).
   - Roles come from the database (user_roles -> roles.kode), never from the client.
   - Unknown username AND wrong password both return 401 code "invalid_credentials" with the SAME message, so accounts cannot be enumerated. Inactive user returns 403 code "account_disabled". A user with no roles returns 403 code "no_role".
   - Issue the token with the existing auth.TokenService.Issue(subject, roles); subject = strconv of users.id. expires_at = now + cfg.Auth.AccessTokenTTL, formatted RFC3339.
   - Login must not care whether the user has a staff row; the attendance service already reports that via ErrNotStaff.
2. GET /v1/classes — inside the existing secured group, any authenticated role.
   200 data [ { "id": 1, "nama_kelas": "1A", "tingkat": 1, "wali_kelas": "Ibu Sari" } ]
   - Only classes of the ACTIVE academic year and is_active classes, ordered by tingkat then nama_kelas. wali_kelas is the staff name or null.

LOCAL RUN SETUP (the repo has NO committed config file and no .env; .env is gitignored. Today 'make run' FAILS config validation because auth.jwt_secret defaults empty and Validate() requires >= 32 chars):
- Create ${BACKEND}/.env (local, gitignored) AND ${BACKEND}/.env.example (committed, placeholder secret) with:
  APP_APP_NAME=backend-ifter
  APP_APP_ENV=development
  APP_HTTP_PORT=8080
  APP_DB_HOST=localhost
  APP_DB_PORT=5432
  APP_DB_USER=app
  APP_DB_PASSWORD=app
  APP_DB_NAME=app
  APP_AUTH_JWT_SECRET=<at least 32 chars, literal, dev only>
  APP_AUTH_JWT_ISSUER=backend-ifter
  APP_AUTH_JWT_AUDIENCE=backend-ifter-api
  APP_AUTH_ACCESS_TOKEN_TTL=12h
  APP_LOG_FORMAT=text
  APP_LOG_LEVEL=debug
- Do NOT add http.allowed_origins. The frontend talks to Go server-side through a Next route handler, so the browser never calls :8080 and CORS stays closed.
- Demo credentials live in db/seed/demo.sql (users guru1 id=1 role guru + staff "Ibu Sari", tu1 id=2 role tu). Its password_hash is the placeholder '!'. Replace BOTH hashes with a REAL bcrypt hash of the password "guru123", generated by actually running bcrypt (a one-off 'go run' in /tmp is fine, never a invented string), and add a one-line SQL comment that this is demo-only data. Keep the seed idempotent.

NEW FRONTEND TRANSPORT (browser never sees the JWT):
- Server env var API_BASE_URL added to src/libs/Env.ts under server: with the matching runtimeEnv entry. AGENTS.md forbids reading process.env outside middleware.
- An httpOnly cookie named "ifter_token" holds the backend JWT. sameSite lax, path "/", secure only when NODE_ENV === "production", maxAge = 12h to match APP_AUTH_ACCESS_TOKEN_TTL.
- POST /api/auth/session  body {username,password} -> forwards to API_BASE_URL/v1/auth/login -> on 200 sets the cookie and returns {user_id, username, nama, roles} to the browser; on 401/403 passes the status through with {code, message} so the form can show a translated error.
- DELETE /api/auth/session -> clears the cookie.
- GET /api/auth/session -> { authenticated: boolean } from cookie presence only (no backend round trip).
- /api/backend/[...path] -> forwards GET/POST/PUT to API_BASE_URL + "/" + path with Authorization: Bearer <cookie>, Content-Type application/json, and returns the Go response body VERBATIM with the same status (the envelope is preserved). If Go returns 401 it deletes the cookie and returns 401 so the client can bounce to sign-in. These handlers live OUTSIDE [locale] so the i18n/Clerk middleware never sees them (src/proxy.ts matcher excludes /api).
`

const PONYTAIL = `
RULES (ponytail mode — smallest complete change):
- Do NOT add features, options, config knobs, abstractions or wrappers nobody asked for. No new npm or Go dependencies beyond promoting an existing one via tidy.
- Match the surrounding code exactly: its layers, naming, error style, comment density. Most code needs NO comment; where you take a shortcut with a known limit write one line: "shortcut: <limit>, <when to upgrade>".
- Every file your change touches must stay coherent: update callers, fixtures and tests your edit breaks, in the same edit.
- Finish the whole assignment. Do not stop at a partial implementation, and do not commit anything.
`

phase('Foundation')

const [backend, transport] = await parallel([
  () => agent(`Work in the Go backend at ${BACKEND} (branch ghal/feat-attendance). Implement the backend half of a presensi integration.
${CONTRACT}

YOUR ASSIGNMENT — backend only. Do not touch ${FRONTEND}.

1. Read first, then follow the existing pattern exactly: internal/attendance/types.go, internal/attendance/service.go, internal/attendance/repository.go, internal/transport/http/attendance.go, internal/transport/http/router.go, internal/transport/http/response/response.go, internal/auth/token.go, internal/config/config.go, db/query/attendance.sql, sqlc.yaml, internal/db/*.go (generated), db/migrations/*, db/seed/demo.sql, Makefile.
2. Add sqlc queries for login and classes to a new db/query file (or extend the existing one the way the repo already does), run "sqlc generate", and commit the regenerated internal/db output.
3. Add the login path: a small service/repository in internal/auth (or wherever the existing layering says it belongs — inspect internal/attendance for the house style) plus internal/transport/http/auth.go handler, wired in router.go as a PUBLIC route under /v1.
4. Add GET /v1/classes as a handler in the existing secured group. Put it wherever the current code puts reference endpoints; reuse the response envelope, slog logger and writeError style of internal/transport/http/attendance.go.
5. Create ${BACKEND}/.env and ${BACKEND}/.env.example exactly as specified.
6. Regenerate db/seed/demo.sql password hashes with a real bcrypt hash of "guru123".
7. Tests, following the existing test style in internal/attendance/service_test.go and internal/transport/http/router_test.go: unit-test credential verification (right password, wrong password, unknown user, inactive user, user with no role) and the roles -> token-subject wiring with a fake repository; extend the router test so /v1/auth/login is reachable without a bearer token and /v1/classes requires one. An integration test against TEST_DATABASE_URL is optional — the unit tests must not need a database.
8. Verify before you finish: run "make check" (fmt-check, vet, test, build) in ${BACKEND} and make it pass. If you need the live database: Postgres is ALREADY LISTENING on 5432 — first try "make migrate-up" and loading the seed with psql inside the running container; if the existing server is not the compose one, diagnose it with "docker ps" and work with what is actually running instead of killing anything. Then start the API ("make run" in the background, or bin/api) and prove both new endpoints with curl: a login that returns a token, a rejected login that returns 401 invalid_credentials, and GET /v1/classes with "Authorization: Bearer <that token>" returning the seeded class. Paste the real curl output into your report. Kill the server you started when done.

${PONYTAIL}

Return a dense report: files created/changed with one-line purpose each, the exact JSON your curl calls returned, test names added, anything you deliberately did not build.`,
    { label: 'backend:auth+classes', phase: 'Foundation', effort: 'high' }),

  () => agent(`Work in the Next.js frontend at ${FRONTEND} (branch ghal/feat-presensi-stitch). Build the transport + session layer for a backend integration. Another agent is building the Go endpoints concurrently: code against the frozen contract below, do NOT try to reach http://localhost:8080.
${CONTRACT}

YOUR ASSIGNMENT — infrastructure only. Do not modify PresensiWorkspace.tsx or any presensi component, and do not touch the mocks yet. Another agent does the screen wiring after you.

1. Read first and obey the repo conventions in ${FRONTEND}/AGENTS.md: absolute "@/..." imports, named exports, single "props" parameter accessed as props.foo, no useMemo/useCallback, avoid useEffect, React.ReactNode not ReactNode, no "any", JSDoc on EVERY exported symbol, user-visible strings always through next-intl, tests co-located as *.test.ts with describe = subject and "verb + object + context" it-titles that avoid mocks.
2. Read these to match existing style: src/libs/Env.ts, src/libs/Arcjet.ts, src/proxy.ts, src/components/QueryProvider.tsx, src/app/[locale]/(auth)/presensi/layout.tsx, src/components/presensi/presensiStatusStyles.ts, src/types/presensi.ts, src/data/presensiRoster.ts, package.json scripts.
3. Implement, creating as few new files as possible:
   - src/libs/Env.ts: add API_BASE_URL to the server schema + runtimeEnv (z.url()). Also add API_BASE_URL=http://localhost:8080 to the local .env file used by "npm run dev" (find which .env the dev script actually loads; do not overwrite existing Clerk keys).
   - src/libs/BackendSession.ts: the cookie name constant plus read / set / clear helpers for the httpOnly "ifter_token" cookie, shared by the route handlers.
   - src/app/api/auth/session/route.ts: POST (login), DELETE (logout), GET (authenticated boolean).
   - src/app/api/backend/[...path]/route.ts: the authenticated passthrough for GET/POST/PUT.
   - src/services/presensiApi.ts: TypeScript DTOs mirroring the backend JSON (Session, SessionAttendance, SessionDetail, ClassRecord, Envelope), the fetch functions (getClasses, createSession, getSession, recordAttendances) that go through /api/backend/..., and the mapper from backend rows to the UI type PresensiStudent. Note the real mismatches and handle them honestly: backend sends "nis" while the UI type has "nisn"; "initials" is derived from the name; status null means 'none'; keterangan maps onto the note field; hasDocument / conflict / statusDetailKey have no backend source and must be left undefined. Keep student_id as the row id (stringified) so saves round-trip correctly.
4. Every fetch must throw something the UI can translate — carry the backend error "code" (and 401 distinctly) rather than a generic Error string. Keep it to one small error type.
5. Add src/services/presensiApi.test.ts covering the pure mapper only (no network, no mocks): a recorded row, an unrecorded row (status null), a row with keterangan, initials derivation, and that id round-trips. Assert the shape, not the implementation.
6. Verify before you finish, in ${FRONTEND}: "npm run check:types", "npx vitest run src/services/" and the repo lint script must pass. Report the real command output.

${PONYTAIL}

Return a dense report: files created/changed with one-line purpose each, the exported function signatures exactly as the wiring agent must call them, the mapper rules, and the verbatim output of the three verification commands.`,
    { label: 'frontend:transport', phase: 'Foundation', effort: 'high' }),
])

if (!transport) {
  log('frontend transport failed — stopping before wiring')
  return { status: 'aborted', reason: 'transport agent failed', backend, transport }
}

phase('Wiring')

const wiring = await agent(`Work in the Next.js frontend at ${FRONTEND} (branch ghal/feat-presensi-stitch). Wire the /presensi screen to the real backend.

${CONTRACT}

WHAT ALREADY EXISTS NOW (built by earlier agents — read it, use it, do not rewrite it):
- src/services/presensiApi.ts with the DTOs, fetch functions and DTO->UI mapper. Its own report:
${JSON.stringify(transport)}
- src/libs/BackendSession.ts, src/app/api/auth/session/route.ts, src/app/api/backend/[...path]/route.ts, and API_BASE_URL in src/libs/Env.ts.
- The Go backend already serves POST /v1/auth/login and GET /v1/classes on http://localhost:8080. Demo logins: guru1 / guru123 (staff "Ibu Sari", role guru, wali kelas of class id 1 "1A") and tu1 / guru123 (role tu). Class 1 has 3 active enrolled students.

YOUR ASSIGNMENT: convert src/components/presensi/PresensiWorkspace.tsx from mock data to TanStack Query, and give it a sign-in gate.

1. Read src/components/presensi/PresensiWorkspace.tsx fully, plus its children PresensiSessionBar, PresensiClassHero, PresensiSessionBanner, PresensiMetricGrid, PresensiRosterList, PresensiRosterToolbar, PresensiSaveBar, PresensiToast, PresensiDispensationModal, and src/data/presensiRoster.ts, src/types/presensi.ts.
2. Replace the mock seed: delete the PRESENSI_ROSTER import and the useState(PRESENSI_ROSTER) seed. Data now comes from: a chosen class + date -> create-or-fetch the session -> its attendances. The backend POST /v1/attendance-sessions is idempotent: it returns the existing session when one already matches class + date, so a plain create-then-read is correct and there is no separate "find session" endpoint to invent.
3. Controls: the screen needs a class picker (from GET /v1/classes) and a date picker. Reuse the existing PresensiSessionBar / PresensiClassHero presentation where a control already exists and add the smallest possible UI where none exists; shadcn/ui components in src/components/ui are the house kit. Do not redesign the page. Default the date to today and the class to the first available.
4. Status edits stay optimistic local state (that code already works); only persistence changes. Wire PresensiSaveBar's onSaveDraft to a useMutation calling recordAttendances with every row that HAS a status (backend rejects an empty array and rejects unrecognised statuses), invalidating the session query on success and reporting the failure through the existing PresensiToast instead of silently swallowing it. Keep "mark remaining present" local until saved. Respect a locked session: the backend answers 409 code "locked", so the save must surface that and the roster should not look editable.
5. Gate: if GET /api/auth/session says unauthenticated, render a minimal in-screen sign-in form (username + password) that posts to /api/auth/session and then starts loading. On a 401 from any backend call, return to that form. Add a sign-out that calls DELETE /api/auth/session — the header in src/app/[locale]/(auth)/presensi/layout.tsx already has the teacher chip; putting sign-out there is fine, keep the styling.
6. i18n: NO hardcoded user-visible strings. Every new label, placeholder, toast title/description and login error goes into BOTH src/locales/en.json and src/locales/fr.json under the existing PresensiPage namespace, and must pass the repo's "check:i18n". French strings may be the same wording as English where a translation is unknown — say so in your report instead of inventing nothing.
7. Leave the other presensi screens alone: src/data/mockAttendance.ts, AttendanceManager and the kedisiplinan feature are OUT OF SCOPE and must stay on their mocks. Do not delete src/data/presensiRoster.ts if anything else still imports it — check with grep first, and if only PresensiWorkspace used it, delete it and its now-stale test rather than leaving dead code.
8. Verify before you finish, in ${FRONTEND}: "npm run check:types", "npx vitest run src/data src/components/presensi src/services", "npm run check:i18n" and the lint script. Report the verbatim output.

${PONYTAIL}

Return a dense report: files changed/created/deleted with one-line purpose each, the final data flow in plain English, the i18n keys you added, what you left mocked, and the verbatim verification output.`,
  { label: 'frontend:presensi-wiring', phase: 'Wiring', effort: 'high' })

phase('Gate')

const GATE_SCHEMA = {
  type: 'object',
  additionalProperties: false,
  required: ['passed', 'commands', 'failures'],
  properties: {
    passed: { type: 'boolean' },
    commands: { type: 'array', items: { type: 'string' } },
    failures: { type: 'array', items: { type: 'string' } },
    summary: { type: 'string' },
  },
}

const gates = await parallel([
  () => agent(`Go backend gate. In ${BACKEND} run "make check" (fmt-check, vet, test, build) and report honestly. If it fails, FIX the failures — minimal, convention-matching fixes — and re-run until green or until you are certain the cause is outside your remit. Do not delete or skip tests to get green, and never use --no-verify equivalents. List each command you ran with its real pass/fail outcome in "commands", and every remaining problem in "failures".`,
    { label: 'gate:go', phase: 'Gate', schema: GATE_SCHEMA }),
  () => agent(`Next.js frontend gate. In ${FRONTEND} run, in order: "npm run check:types", "npm run check:i18n", the lint script from package.json, and "npx vitest run src/data src/components/presensi src/services". If anything fails, FIX it with the smallest convention-matching change and re-run until green or clearly blocked. Do not weaken or delete assertions to get green. Report each command with its real outcome in "commands" and remaining problems in "failures".`,
    { label: 'gate:ts', phase: 'Gate', schema: GATE_SCHEMA }),
])

return { backend, transport, wiring, gates }
