# Employee Support & Feedback Portal

Internal portal where employees raise IT / HR / facility issues and send feedback or suggestions, and where support staff and admins review, assign, comment, track and resolve them.

**Stack:** React 19 + TypeScript + Tailwind 4 (Vite) · Go + Fiber v2 · PostgreSQL · JWT (HS256) · Postman collection · Git

```
React  ->  Go REST API  ->  middleware (JWT + role)  ->  controllers  ->  services  ->  repositories  ->  PostgreSQL
```

```
backend/
  main.go                 server, middleware chain, graceful shutdown, `migrate up|down` CLI
  config/                 env-based config
  database/               pgx pool + embedded migration runner
  middleware/             auth.go (JWT), role.go (RBAC)
  models/                 entities + workflow rules (rules.go: transitions, role checks)
  schemas/                request/response DTOs + validation
  controllers/            HTTP only: parse, validate, call service, render
  services/               business rules, transactions, notifications, seed
  repositories/           all SQL
  routes/                 URL -> middleware -> controller wiring
  utils/                  errors, responses, JWT, bcrypt, paging
  migrations/             NNN_name.up.sql / NNN_name.down.sql (embedded into the binary)
frontend/                 React + Tailwind app
postman/                  collection + local environment
scripts/                  smoke-test.mjs (API test), generate-postman.mjs
```

## Run it locally

Prerequisites: Go 1.22+, Node 20+, PostgreSQL 13+.

1. **Database** (once). Pick your own password:
   ```sql
   CREATE ROLE employee_support LOGIN PASSWORD '<your-password>';
   CREATE DATABASE employee_support OWNER employee_support;
   ```
2. **Backend config:** `cp backend/.env.example backend/.env`, then set `DATABASE_URL` (with that password) and a random `JWT_SECRET` (32+ chars). `backend/.env` is git-ignored.
3. **Start the API** (migrations and the seed run automatically on start):
   ```
   cd backend
   go run .            # listens on :8095
   ```
4. **Start the UI:**
   ```
   cd frontend
   npm install
   npm run dev         # http://localhost:5173, proxies /api to :8095
   ```

Seeded on the first start when the `users` table is empty:

| Role | Login | Password |
|---|---|---|
| ADMIN | `admin@company.local` (from `SEED_ADMIN_EMAIL`) | `SEED_ADMIN_PASSWORD` in `.env` (`.env.example` uses a placeholder, change it) |
| SUPPORT | `support@company.local` | `Support@123` (only if `SEED_DEMO_DATA=true`) |
| EMPLOYEE | `employee@company.local`, `anita@company.local` | `Employee@123` (only if `SEED_DEMO_DATA=true`) |

You can log in with the email **or** the employee ID (e.g. `EMP1001`). Demo seeding is for development only; leave `SEED_DEMO_DATA=false` anywhere real.

### Migrations
Applied automatically at startup. Manually: `go run . migrate up` / `go run . migrate down` (reverts the latest one). `up` and `down` were both exercised against a scratch database.

### Production build
`cd frontend && npm run build` produces `frontend/dist`. Serve it from any static host and set `VITE_API_URL` at build time if the API is on another origin (and add that origin to `CORS_ORIGINS`). Build the API with `cd backend && go build -o server.exe .` (any OS target).

## Testing

| What | Command |
|---|---|
| Go vet + unit tests | `cd backend && go vet ./... && go test ./...` |
| API smoke test (needs the API running with the demo seed) | `node scripts/smoke-test.mjs` (add `--rate-limit` to also test login throttling; this locks your IP out of login for about a minute) |
| Frontend type-check + build | `cd frontend && npm run build` |
| Postman | import `postman/Employee-Support-Portal.postman_collection.json` and `postman/Local.postman_environment.json`; run *Auth > Login (...)* first, the token is stored automatically |

`scripts/generate-postman.mjs` regenerates the Postman files.

Unit tests cover: every status transition (valid and invalid, terminal states), employee edit/cancel rules, role checks (`CanChangeStatus`, assignee/staff checks), the RBAC middleware through a real Fiber app (401/403/200 matrix), bearer-token parsing, request validation for every DTO, list-filter parsing (incl. SQL-injection-style sort values), password policy, bcrypt, JWT (expired, tampered, wrong secret), pagination, upload filename sanitising and extension whitelist.

## API summary

All responses: `{"data": ...}` (lists also have `"meta": {page, limit, total, total_pages}`); errors: `{"error": {"code", "message", "details?"}}` with 400/401/403/404/409/413/422/429/500.

| Module | Endpoints |
|---|---|
| Auth | `POST /api/auth/login` · `GET /api/auth/me` · `PUT /api/auth/change-password` |
| Profile | `GET/PUT /api/users/profile` · `GET /api/departments` |
| Tickets | `POST /api/tickets` · `GET /api/tickets/my` · `GET /api/tickets/:id` · `PUT /api/tickets/:id` (requester, only while OPEN) · `PUT /api/tickets/:id/cancel` |
| Staff tickets | `GET /api/admin/tickets` (**one** endpoint: `status`, `priority`, `category` (comma lists), `assigned_to` (id / `me` / `unassigned`), `search`, `page`, `limit`, `sort` e.g. `-created_at`, `priority`) · `PUT /api/admin/tickets/:id/assign` · `/status` · `/priority` |
| Comments / history | `POST/GET /api/tickets/:id/comments` · `GET /api/tickets/:id/history` |
| Feedback | `POST /api/feedback` · `GET /api/feedback/my` · `GET /api/admin/feedback` · `GET /api/admin/feedback/:id` |
| Dashboards | `GET /api/dashboard` · `GET /api/admin/dashboard` · `GET /api/admin/dashboard/ticket-stats?days=30` |
| Admin users | `GET /api/admin/users` · `GET /api/admin/users/:id` · `PUT /api/admin/users/:id` |
| Phase 2 (built) | `POST/GET /api/tickets/:id/attachments` · `GET /api/notifications` |

### Workflow

```
OPEN -> ASSIGNED -> IN_PROGRESS -> RESOLVED -> CLOSED
                                     |  ^
                                     +--+  (RESOLVED -> IN_PROGRESS = re-open)
OPEN / ASSIGNED -> CANCELLED         CLOSED and CANCELLED are terminal
```
Enforced on the server in `models/rules.go`; the only place the rules live. Assigning an OPEN ticket moves it to ASSIGNED automatically (that is the only way into ASSIGNED).

## Assumptions and what was added beyond the spec

**Roles & permissions**
- EMPLOYEE, SUPPORT, ADMIN. Staff = SUPPORT + ADMIN: both can list/assign tickets, comment, change priority, view feedback and dashboards. **Only ADMIN manages users.**
- Status changes: ADMIN on any ticket; SUPPORT only on tickets assigned to them. Anyone on staff can assign (to any active SUPPORT/ADMIN user).
- Employees see only their own tickets/comments/history/attachments; another employee's ticket returns **404** (existence is not revealed).
- `is_internal` comments (staff-only notes) are hidden from employees and employees cannot post them.
- Requester may edit (category, subject, description, priority) only while OPEN; may cancel while OPEN or ASSIGNED. Staff cancel through the status endpoint.

**Database** (`backend/migrations`)
- `departments`, `users.is_active`, `phone`, `designation`, `updated_at`; unique case-insensitive email; CHECK constraints for category/priority/status/role/feedback type; FKs and indexes on all lookup/filter columns.
- `ticket_number` generated as `TKT-000001` from a sequence.
- `ticket_history` extended with `action`, `old_value`, `new_value`, `note` so assignment, priority, edits and cancellations are recorded as well as status changes.
- `comments.is_internal`, `feedback` status workflow (NEW, REVIEWED, ACTIONED, ARCHIVED) with `PUT /api/admin/feedback/:id/status`.
- `attachments` and `notifications` tables (phase 2), `schema_migrations`.

**Extra endpoints** (needed to make the spec usable): `POST /api/admin/users` (create user), `GET /api/admin/assignees` (staff dropdown), `GET /api/departments`, `PUT /api/admin/feedback/:id/status`, `GET .../attachments/:id/download`, `PUT /api/notifications/:id/read`, `PUT /api/notifications/read-all`.

**Security**
- bcrypt (cost 12), password policy (8-72 chars, upper + lower + digit), JWT HS256 with 8 h expiry (configurable), issuer and algorithm pinned.
- The auth middleware reloads the user on every request, so deactivating a user or changing a role takes effect immediately even for tokens already issued.
- Login rate limit (per IP, `LOGIN_RATE_LIMIT` per minute) plus a global limiter; constant-time-ish login for unknown users; generic error for bad credentials.
- Security headers (helmet), CORS restricted to `CORS_ORIGINS`, request IDs and request logging, panic recovery, body size limit, graceful shutdown.
- All SQL is parameterised; sort columns are whitelisted; LIKE wildcards in search are escaped.
- Uploads: extension whitelist, size limit (`MAX_UPLOAD_MB`), max 10 per ticket, random stored names outside the web root, sanitised display names, served only as `attachment` with `nosniff` after an access check.
- Admin cannot deactivate or re-role themselves. Secrets only in the git-ignored `backend/.env`; `.env.example` is committed.

**Phase 2 (built)**
- Attachments (upload, list, download). Files are stored on local disk (`UPLOAD_DIR`).
- In-app notifications (assigned, status changed, priority changed, new comment, new attachment, cancelled) with an unread counter and a bell in the UI.
- **Not built:** email delivery (notifications are in-app only), cloud/object storage (S3 etc.), virus scanning of uploads.

**Other choices**
- Login accepts email or employee ID. Passwords are not forced to change on first login (the seeded admin password should be changed via Profile).
- Comments and uploads are closed on CLOSED/CANCELLED tickets.
- Admin dashboard includes counts, by status/priority, avg resolution time, last-N-days created vs resolved and per-staff workload.

## Verification status (honest report)

Verified in this environment (Windows, Go 1.27, Node 24, PostgreSQL 13):
- `go build`, `go vet ./...` clean; all Go unit tests pass.
- Migrations up, down (all three) and up again on a scratch database.
- `scripts/smoke-test.mjs` against the running API: **123 checks, 0 failures** (login/JWT, profile, ticket create/edit/cancel, access isolation between employees, every admin filter/sort/pagination, assign/status/priority with history, invalid transitions, support-vs-admin rules, comments incl. internal notes, attachments, notifications, feedback, both dashboards, user management, password change, deactivation, CORS, malformed input, login rate limit).
- Frontend: `tsc` type-check and production build pass. In a real browser I checked: employee login, dashboard, creating a ticket, ticket detail; admin login, dashboard, ticket list with a priority filter, assigning a ticket, posting an internal note and seeing history update. No console errors.

Not verified:
- The Postman collection is generated and valid JSON, but it was **not executed** (neither the Postman CLI nor Newman is on this machine's PATH). The same flows are covered by the smoke test.
- Not every UI screen was clicked through (profile/password form, users admin page, feedback pages, notification bell dropdown, file upload from the browser were compiled but not manually exercised). The APIs behind them are covered by the smoke test.
- No load/performance testing; no automated browser (E2E) tests; no automated Go tests that hit the database (the DB-dependent behaviour is covered by the smoke test instead).
