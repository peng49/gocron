# gocron · Laravel Go

## Stack

- Backend: Laravel Go (`go.laravel.com v0.2.0`), Go 1.27+, MySQL.
- Frontend: Vue 3 + Element Plus + TypeScript + Pinia + Vite, served as a standalone SPA.
- Agent: the legacy `gocron-node` binary and gRPC protocol are reused unchanged.

## Conventions

- The Go module is `app`; imports start with `app/`.
- `bootstrap/app.go` wires routes, views, database drivers, migrations, seeders, jobs, listeners, schedule, and services.
- Layering is `handler → actions → models`:
  - `handlers/<resource>/` only binds HTTP input, calls an action or model, and renders the legacy envelope.
  - `actions/` holds reusable multi-step domain logic as package-level functions, one file per domain.
  - `models/<model>.go` owns table names, SQL, CRUD, and relation queries.
- Do not put table names or `db.Table(...)` outside `models/`. Actions may use `db.Transaction` and call models.
- Simple single-table reads may call models directly from a handler. Multi-step writes, transactions, scheduler, rpc, and process-monitor calls belong in `actions/`.
- `services/` is the Laravel Go dependency container only (`Services`, `New`, `From`). Do not put business logic there.
- Infrastructure lives in `support/`:
  - `support/api/` — legacy JSON envelope and request helpers.
  - `support/auth/` — JWT, password hashing, and claims context.
  - `support/ldap/` — LDAP settings and authentication.
  - `support/scheduler/` — dynamic cron scheduler and task execution.
  - `support/processmonitor/` — process-worker reconciliation.
  - `support/rpc/` — gRPC client and generated protocol.
- HTTP middleware lives in `middleware/` (`auth.go`, `operatelog.go`).
- Web routes live in `routes/web.go`, API routes in `routes/api.go`, channel authorizers in `routes/channels.go`.

## Legacy compatibility

These are deliberate deviations from the default skeleton:

- Existing MySQL tables are used as-is; migrations and schema dumps are empty.
- Passwords remain `md5(password + salt)` so existing users can log in.
- Authentication uses the existing `Auth-Token` JWT header instead of session auth.
- The frontend is a standalone Vue SPA instead of Inertia.
- Dynamic scheduled tasks are stored in the `task` table and run by `cron:work`, not by the code-defined `Schedule`.

Do not change these without a migration/rollout plan.

## Commands

```powershell
go build -o gocron.exe .
npm run build
npm run check
go test ./...

.\gocron.exe                 # Web/API
.\gocron.exe cron:work       # Dynamic task scheduler
.\gocron.exe process:monitor # Process worker reconciliation
```

## Testing

- Unit tests live beside their packages, e.g. `auth/password_test.go`, `audit/operatelog_test.go`.
- Feature tests live in `tests/feature` and use `tests.New(t)`, which builds `bootstrap.Options()` with an in-memory SQLite database.
- Do not run feature tests against a production MySQL database.

## Migration phase

The legacy backend still lives at the repository root. Do not delete it until the new version has passed sign-off and the migration to the root directory is explicitly approved.
