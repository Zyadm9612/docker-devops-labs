# Day 04 – Docker Compose IT Support Platform

## Overview

Day 03 wired the API and the database by hand: separate `docker run` commands, a network, a volume, and a schema created with `psql` after the first API call failed. Day 04 puts the same stack in one compose file. The Go API (`it-support-api:v02`) and PostgreSQL run as two services, the API waits for a database healthcheck before it starts, and `init.sql` builds the schema and seed rows on the first start. Taking the stack down and bringing it back up leaves all four tickets in place. Everything ran on a RHEL 9 lab VM.

| Component | Value |
| --- | --- |
| API | `it-support-api:v02`, service `api`, container `compose-api`, published on `8084:8080` |
| Database | `postgres:18`, service `db`, container `compose-db`, database `support_db`, server 18.7 in the logs |
| Network | `compose-network` (user-defined bridge) |
| Volume | `compose_data` at `/var/lib/postgresql` |
| Init | `init.sql` mounted at `/docker-entrypoint-initdb.d/init.sql` |
| Endpoints | `GET /health`, `GET /tickets`, `POST /tickets` |

## Architecture

```
  host :8084
      |
      v
  compose-api   it-support-api:v02   (service api)
      |  db:5432 over compose-network
      v
  compose-db    postgres:18          (service db)
      |
      v
  compose_data volume -> /var/lib/postgresql
```

## Build and start

```
cp .env.example .env     # fill in real values before the first run
docker compose config --quiet
docker compose up -d
docker compose ps
```

`.env` does two jobs: `env_file` hands `POSTGRES_USER`, `POSTGRES_PASSWORD` and `POSTGRES_DB` to the database container, and compose reads the same file to fill `${...}` in the API's `DATABASE_URL`. Only the API is published; the database is reached at `db:5432` on `compose-network`. The start order is not luck. `db` carries a `pg_isready` healthcheck against `support_db`, and `api` declares `depends_on: db: condition: service_healthy`, so compose starts `compose-db`, waits for the healthcheck to pass, and only then starts `compose-api`.

`init.sql` is mounted read-only into `/docker-entrypoint-initdb.d/`, which the postgres image runs once against an empty data directory: the `tickets` table plus three seed rows, with no manual `psql` step. The first start logs `PostgreSQL init process complete; ready for start up.`

## API testing

```
curl -i http://localhost:8084/health
curl -i http://localhost:8084/tickets
curl -i -X POST http://localhost:8084/tickets -H "Content-Type: application/json" \
  -d '{"title": "Docker Compose Persistence Test", "status": "Open"}'
```

`/health` returned `200` with `API is running`, `GET /tickets` returned `200` with the three seeded tickets, and the POST returned `201` with `{"id":4,...}`. The next GET listed all four.

## Backup verification

```
docker compose exec db pg_dump -U postgres -d support_db > persistence-backup.sql
grep -A 6 'COPY public.tickets ' persistence-backup.sql
```

The dump ended with `PostgreSQL database dump complete` and exit code 0. Its `COPY public.tickets` block lists all four rows, ids 1 to 4, matching what the API serves. Nothing was restored from it.

## Persistence test

```
docker inspect compose-db --format '{{range .Mounts}}{{println .Type .Name .Destination}}{{end}}'
docker compose down
docker compose up -d
docker compose logs db | grep -i 'Skipping initialization'
curl http://localhost:8084/tickets
```

`down` removed `compose-api`, `compose-db` and `compose-network`; `up -d` recreated them. The API then returned all four tickets with their original ids, and the database logged `PostgreSQL Database directory appears to contain a database; Skipping initialization`. The volume kept the data, the init script stayed out of the way, and no restore was needed.

## Troubleshooting

| Symptom | Cause | Fix |
| --- | --- | --- |
| `services.api: container_name "compose-db" is already in use by service {}` | both services declared the same `container_name` | give each its own name (`compose-api`, `compose-db`), then `docker compose config --quiet` to confirm |
| `FATAL: database "postgres" does not exist` | `psql` pointed at `postgres` and repeated the service name as an argument; the cluster only has `support_db` | `docker compose exec db psql -U postgres -d support_db -c "..."` |
| `psql: error: option requires an argument -- 'c'`, empty backup | `psql` is a query client; a dump needs `pg_dump` | `docker compose exec db pg_dump -U postgres -d support_db > persistence-backup.sql` |
| `ls: cannot access 'persistence-backup.sql': No such file or directory` | the redirect created `presistence-backup.sql` (spelling) | `mv presistence-backup.sql persistence-backup.sql` |

## Screenshots

Three captures are embedded below. The other six are in `screenshots/`: `01` the database started alone with its seed rows, `02` the duplicate-name config fix, `04` the POST and the `psql` mistakes, `07` to `09` the compose and init files as they are on the VM.

![Compose stack up, API healthy and serving tickets](screenshots/03-compose-up-api-health-and-tickets.jpg)

![Backup dump holding all four records](screenshots/05-backup-dump-verified-four-records.jpg)

![Main persistence evidence: full stack recreated, four records intact](screenshots/06-persistence-after-full-recreate.jpg)

## Key lessons

- `depends_on` with `condition: service_healthy` is what makes the ordering real; plain `depends_on` only waits for the container to exist.
- `init.sql` runs only against an empty data directory, so `Skipping initialization` on the second start is the proof the volume owns the data now.
- One compose file replaced Day 03's manual `docker run` steps, and it documents ports, dependencies, storage and startup order in one place.
