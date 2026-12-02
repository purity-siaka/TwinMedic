# Twin Gates Medical Services

A full-stack clinic operations starter built with a Go API, PostgreSQL, GORM, and a Next.js/TypeScript/Tailwind dashboard.

## Features

- Staff sign-in with role-based access and an HTTP-only session cookie.
- Patient contact and demographic records with generated record numbers and search.
- Appointment scheduling, clinician assignment, and status updates.
- Invoice creation, amount tracking, and payment status management.
- Staff directory and administrator-managed staff account creation.
- Daily operations dashboard.
- PostgreSQL schema creation through GORM migrations.

## Run locally with Docker

1. Copy `.env.example` to `.env`.
2. Set `POSTGRES_PASSWORD` to a unique database password, `JWT_SECRET` to a random secret of at least 32 characters, and `BOOTSTRAP_ADMIN_PASSWORD` to a unique password of 12–72 characters. The example intentionally leaves secrets blank, so the stack will not start until you set them. Set `CURRENCY` to the clinic's three-letter ISO 4217 currency code.
3. Start the services from the project root:

   ```powershell
   docker compose up --build
   ```

4. Open [http://localhost:3000](http://localhost:3000) and sign in with the bootstrap administrator email and password from `.env`.

The API is available internally to the web application at `http://api:8080`; PostgreSQL data is stored in the `postgres_data` Docker volume. Stop the services with `docker compose down`. The volume is retained unless explicitly removed.

## Run services without Docker

- Start PostgreSQL and set `DATABASE_URL` to a PostgreSQL connection string in GORM's keyword/value format.
- Set `JWT_SECRET`, `BOOTSTRAP_ADMIN_NAME`, `BOOTSTRAP_ADMIN_EMAIL`, and `BOOTSTRAP_ADMIN_PASSWORD` in the environment.
- Start the API with `go run ./cmd/api`.
- In `web`, install dependencies with `npm install`, then start Next.js with `npm run dev`. By default, the Next.js API rewrite targets `http://localhost:8080`; set `API_INTERNAL_URL` if the API runs elsewhere.

## API overview

All routes except health check and sign-in require a valid session cookie.

| Method | Route | Purpose |
| --- | --- | --- |
| `GET` | `/api/health` | Health check |
| `POST` | `/api/auth/login` | Sign in |
| `POST` | `/api/auth/logout` | Sign out |
| `GET` | `/api/auth/me` | Current staff member |
| `GET` | `/api/dashboard` | Daily dashboard summary |
| `GET`, `POST` | `/api/patients` | Search/list and create patients |
| `GET`, `PUT`, `DELETE` | `/api/patients/{id}` | Read, update, and remove patient records |
| `GET`, `POST` | `/api/appointments` | List and create appointments |
| `PUT`, `DELETE` | `/api/appointments/{id}` | Update or remove appointments |
| `GET`, `POST` | `/api/invoices` | List and create invoices |
| `PUT` | `/api/invoices/{id}` | Update invoices |
| `GET` | `/api/staff` | List active staff |
| `POST` | `/api/staff` | Create a staff account (admin only) |

Roles: `admin`, `doctor`, `nurse`, `receptionist`, `finance`. Admins and receptionists may remove patient and appointment records. Invoice changes are restricted to admins, receptionists, and finance staff.

## Checks

```powershell
go test ./cmd/... ./internal/...
go vet ./...
Set-Location web
npm run build
```

## Important deployment note

This is a clinic-management foundation, not a certified electronic health record or a declaration of HIPAA or other regulatory compliance. It stores patient identifiers and contact details, appointment reasons, and billing data; it does not implement clinical notes, prescriptions, payment processing, immutable audit logs, user password recovery, backup orchestration, or production TLS. Before using real patient data, arrange a security and privacy assessment, production-grade secret and TLS management, restricted network access, tested encrypted backups and retention policies, audit monitoring, and any controls required by local law. Use synthetic data for development.
