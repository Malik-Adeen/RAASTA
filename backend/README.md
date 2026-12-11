# Raasta backend

Go service: REST (`/api/v1`) and WebSocket (`/ws`), event-driven internally.
API contract: `docs/06-api.md`.

## Run the database
    docker compose up -d db

On this Windows PC `docker` is not on PATH; use
`& "C:\Program Files\Docker\Docker\resources\bin\docker.exe" compose up -d db`
or add that folder to PATH. A fresh volume also creates `raasta_test`
(`initdb/01-test-db.sql`) so integration tests never touch the seeded data.

## Configure
    cp .env.example .env && export $(grep -v '^#' .env | xargs)

| Variable | Default | Meaning |
|---|---|---|
| `DATABASE_URL` | required | Postgres connection string |
| `JWT_SECRET` | required | HS256 secret, at least 32 bytes |
| `PORT` | `8080` | HTTP port |
| `JWT_TTL` | `24h` | Token lifetime |
| `GEO_PROVIDER` | `simple` | `simple` (grid router + gazetteer) or `osrm` |
| `OSRM_URL` | empty | Required when `GEO_PROVIDER=osrm` |
| `ALLOWED_ORIGINS` | empty | Comma list for CORS and WebSocket origin check |
| `TRACK_RATE_PER_MIN` | `120` | Per-IP limit on `GET /track/{id}` (0 = off) |
| `LOGIN_RATE_PER_MIN` | `10` | Sign-in attempts a minute per client IP (login + register) and per email (login); 0 = off |
| `TRUSTED_PROXY_HOPS` | `0` | Reverse proxies that append `X-Forwarded-For`; the client IP is read from the right (Azure Container Apps: 1) |
| `ALERT_SWEEP` | `60s` | Interval of the unassigned/overdue alert sweep |
| `SEED_PASSWORD` | `raasta-demo-123` | Seed command only |
| `TEST_DATABASE_URL` | unset | Integration tests (skipped when unset) |

## Run the API
    go run ./cmd/api
    curl localhost:8080/healthz

Migrations run automatically at start-up.

## Seed demo data
    go run ./cmd/seed          # only on an empty database
    go run ./cmd/seed -reset   # wipe every app table first (keeps schema_migrations), then seed

Run it from `backend/`. Without `-reset` the seed refuses to run when the database already has users.
`-reset` truncates all tables in schema `public` except `schema_migrations` (`TRUNCATE ... RESTART IDENTITY CASCADE`),
so never point it at a database you want to keep. Creates 9 riders, 3 customers, 3 hubs and 40 orders covering every status.

Photos:
- Parcel photos are embedded in the binary (`//go:embed photos/pickup photos/delivery`, 32 images each). Every order
  that has been collected (picked_up, in_transit, out_for_delivery, delivered, failed, rescheduled, returned_to_sender)
  gets a pickup photo and delivered orders also a delivery photo, cycling through the pictures, taken by the assigned rider.
- Rider portraits are read from disk at run time, not embedded, so a missing folder never breaks the build:
  `-photos <dir>` (default `cmd/seed/photos/riders`) holding `r-01.jpg` .. `r-09.jpg` (rider N gets `r-0N`).
  If the folder or a file is missing, that portrait is skipped and the seed prints a note.

Demo logins (local demo credentials;
password is `SEED_PASSWORD`, default `raasta-demo-123`):

| Role | Email |
|---|---|
| admin | `admin@raasta.pk` |
| dispatcher | `dispatch@raasta.pk` |
| customer (Ayesha Khan, owns every order) | `ayesha.khan@raasta.pk` |
| rider (Imran Qureshi) | `imran.qureshi@raasta.pk` |
| rider (Usman Tariq) | `usman.tariq@raasta.pk` |
| rider (Hira Javed) | `hira.javed@raasta.pk` |
| rider (Faisal Mehmood) | `faisal.mehmood@raasta.pk` |
| rider (Kamran Akhtar) | `kamran.akhtar@raasta.pk` |
| rider (Ali Haider) | `ali.haider@raasta.pk` |
| rider (Zainab Raza) | `zainab.raza@raasta.pk` |
| rider (Saad Iqbal) | `saad.iqbal@raasta.pk` |
| rider (Hamza Yousaf) | `hamza.yousaf@raasta.pk` |

## Tests
    go test ./...
    # add -race on a machine with CGO enabled

Integration tests (store package) need a running Postgres (Docker) and
`TEST_DATABASE_URL`; without it they skip:

    docker compose up -d db
    TEST_DATABASE_URL=postgres://raasta:raasta@localhost:5432/raasta_test?sslmode=disable go test ./internal/store/

## Docker
`docker build -t raasta-api .` builds a distroless, non-root image of the API (migrations run on start). See `docs/08-deployment-azure.md` for the Azure runbook.
