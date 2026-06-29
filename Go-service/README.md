# Go-service

A standalone Go microservice that generates PDF reports for students. It
consumes the existing Node.js backend's API - it never connects to
PostgreSQL directly.

## How it works

1. `GET /api/v1/students/:id/report` is requested.
2. The service authenticates against the Node backend (`POST /auth/login`)
   using a service-account credential (defaults to the seeded admin demo
   account), the same way the React frontend does: cookie-based session +
   `X-CSRF-Token` header. The session is cached and reused; on a `401` it
   transparently refreshes (`GET /auth/refresh`) or re-logs in.
3. It calls `GET /api/v1/students/:id` on the Node backend.
4. The returned JSON is rendered into a PDF (via
   [`github.com/go-pdf/fpdf`](https://github.com/go-pdf/fpdf)) and streamed
   back as a downloadable file.

## Prerequisites

- PostgreSQL running and seeded (`seed_db/tables.sql`, `seed_db/seed-db.sql`)
- The Node.js backend running (`cd backend && npm start`, default port 5007)

## Run

```bash
cd Go-service
cp .env.example .env   # adjust if your backend runs elsewhere
go run .
```

The service listens on `:8090` by default.

## Test

```bash
curl -o report.pdf http://localhost:8090/api/v1/students/4/report
```

This should download a PDF (`Content-Type: application/pdf`) containing
the student's basic, academic, parent/guardian and address information.
Use a student `id` that actually exists - if there are no students yet,
create one first via `POST /api/v1/students` on the Node backend.

A `404 {"error":"Student not found"}` means the Node API itself returned
no such student; a `502` means the Go service couldn't reach/authenticate
against the Node backend.

## Configuration

| Env var              | Default                                | Description                          |
|-----------------------|-----------------------------------------|---------------------------------------|
| `PORT`                | `8090`                                  | Port this service listens on          |
| `NODE_API_BASE_URL`   | `http://localhost:5007/api/v1`          | Node backend base URL                 |
| `NODE_API_USERNAME`   | `admin@school-admin.com`                | Login used to call the Node API       |
| `NODE_API_PASSWORD`   | `3OU4zn3q6Zh9`                          | Password for the above account        |
