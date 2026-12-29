# Day 03 – IT Support Platform

## Overview
Day 02 containerised one service. Day 03 runs a platform around it: a Go REST API backed by PostgreSQL 18, both on a user-defined bridge network, with the database files on a named volume so they outlive the container. Everything ran on a RHEL 9 lab VM.

| Component | Value |
| --- | --- |
| API | `it-support-api:v01`, container `support-report`, published on `8083:8080` |
| Database | `postgres:18`, container `support-db`, database `support_db` |
| Network | `support-network` (user-defined bridge) |
| Volume | `support_data` at `/var/lib/postgresql` |
| Endpoints | `GET /tickets`, `POST /tickets`, `GET /health` |

## Architecture
```mermaid
flowchart LR
  C[Client] -->|localhost:8083| A[support-report<br/>it-support-api:v01]
  A -->|support-network| D[support-db<br/>postgres:18]
  D --- V[(support_data<br/>/var/lib/postgresql)]
```

## Layout
```text
Day-03-IT-Support-Platform/
├── Dockerfile       # golang:1.28-rc-alpine builder -> FROM scratch
├── app/go.mod       # module it-support-api, github.com/lib/pq v1.10.9
├── app/main.go      # /health and /tickets handlers
├── .env.example     # placeholders only, copied to .env
├── .gitignore       # keeps .env and *.sql dumps out of git
└── screenshots/
```

## Build, deploy and storage
The Dockerfile builds in two stages. The builder copies `app/go.mod` and `app/main.go`, runs `go mod tidy`, and compiles a static binary with `CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-w -s" -o /out/server .`. The final stage is `FROM scratch`: it carries only `/server`, runs as `USER 65532:65532`, exposes 8080, and has no shell inside. Copy `.env.example` to `.env` and fill in the real values before the first run.
```bash
docker build -t it-support-api:v01 .
docker run -d --name support-db --network support-network \
  --env-file .env -v support_data:/var/lib/postgresql postgres:18
docker run -d --name support-report --network support-network \
  --env-file .env -p 8083:8080 it-support-api:v01
```
Both containers join `support-network`, so the API reaches the database by container name (`support-db`) instead of an IP, and only the API is published to the host, on `8083` → `8080`. `support_data` is mounted over `/var/lib/postgresql`, where the image keeps its cluster:
```bash
docker inspect support-db --format '{{range .Mounts}}{{println .Type .Name .Destination}}{{end}}'
# volume support_data /var/lib/postgresql
```

## Database schema
The image starts an empty cluster, and the first API call proved it: `curl http://localhost:8083/tickets` returned `pq: relation "tickets" does not exist`.
```sql
CREATE TABLE tickets (
  id SERIAL PRIMARY KEY, title VARCHAR(100) NOT NULL, status VARCHAR(20) DEFAULT 'Open'
);
INSERT INTO tickets (title, status) VALUES ('Network is down', 'Open'),
  ('Printer not working', 'Open'), ('Server is slow', 'In Progress');
```

## API testing
```bash
curl http://localhost:8083/health   # API is running
curl http://localhost:8083/tickets
curl -X POST http://localhost:8083/tickets -H "Content-Type: application/json" \
  -d '{"title": "Persistence Test", "status": "Open"}'
```
The POST returned `{"id":4,...}`, the next GET listed all four tickets, and the browser at `http://localhost:8083/tickets` returned the same JSON. Any other method on `/tickets` returns 405; invalid JSON returns 400 and a database error returns 500.

## Backup verification
```bash
docker exec support-db pg_dump -U postgres -d support_db > persistence-backup.sql
grep -A 6 '*COPY public.tickets ' persistence-backup.sql   # all four rows
```
**The first backup was empty.** `backup.sql` was taken before the table existed: `grep -nE 'CREATE TABLE|COPY|INSERT INTO' backup.sql` returned nothing and `\dt public.*` reported *Did not find any tables named public.*. The test records were recreated from scratch before the persistence test, and the dump above is the one that holds data.

## Persistence test
```bash
docker stop support-db && docker rm support-db
docker run -d --name support-db --network support-network --env-file .env \
  -v support_data:/var/lib/postgresql postgres:18
docker exec support-db pg_isready -U postgres -d support_db
```
`pg_isready` answered `accepting connections`, and `GET /tickets` returned all four tickets with their original IDs: 100% retention, with no restore from the dump needed. Four records existed before removal, the dump holds all four, and the lab quiz finished at 80%.

## Troubleshooting
| Symptom | Cause | Fix |
| --- | --- | --- |
| `pq: relation "tickets" does not exist` | The database starts empty; the API does not create its schema | Create the table with the DDL above, then confirm with `docker exec support-db psql -U postgres -d support_db -c '\dt public.*'` |
| The dump holds no ticket rows | It was taken before the table existed | Recreate the data, dump again, and check `grep '*COPY public.tickets '` |
| The API cannot resolve `support-db` | The containers are not on the same network | `docker network inspect support-network` and confirm both are attached |
| `password authentication failed for user "postgres"` | `--env-file .env` was not passed, or its values are wrong | Pass it on every `docker run` and keep `DATABASE_URL` matching the `POSTGRES_*` values |
| `curl` POST fails or sends a cut-off body | The JSON was not quoted, or `Content-Type` was missing | Wrap the payload in single quotes and send `-H "Content-Type: application/json"` |
| `docker exec -it support-report sh` fails | The final image is `FROM scratch`, so there is no shell | Debug from the builder stage or a temporary `golang:1.28-rc-alpine` container |

## Screenshots
| File | Shows |
| --- | --- |
| `03-postgresql-records.jpg` | The table created and the first three tickets inserted in `psql`, after the API reported the table missing |
| `04-named-volume.jpg` | `docker inspect` showing `support_data` at `/var/lib/postgresql`, with the POST that added the fourth ticket |
| `05-api-get-post.jpg` | `GET /tickets` in the browser, returning all four records as JSON |
| `06-database-backup.jpg` | `pg_dump` of `support_db` and the `COPY public.tickets` block listing all four rows |
| `07-persistence-success.jpg` | `docker stop`, `rm` and `run` on the same volume, `pg_isready`, and all four tickets still returned |
