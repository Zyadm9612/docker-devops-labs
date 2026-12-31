# Docker & DevOps Labs

Hands-on Docker and DevOps labs, documented as I work through them: the commands I ran, the problems I hit in the lab environment, and the screenshots that go with each step.

## Technologies used

- Docker
- Nginx
- Go
- PostgreSQL
- Red Hat Enterprise Linux 9 (lab VM)

## Repository structure

```text
docker-devops-labs/
├── README.md
├── Day-01-Docker-Fundamentals/
│ ├── README.md
│ └── screenshots/
├── Day-02-Dockerfile-Image-Optimization/
│ ├── README.md
│ └── screenshots/
├── Day-03-IT-Support-Platform/
│ ├── README.md
│ └── screenshots/
└── Day-04-Docker-Compose/
 ├── README.md
 └── screenshots/
```

## Completed labs

| Lab | Topic | Status |
| --- | --- | --- |
| [Day 01 – Docker Fundamentals](Day-01-Docker-Fundamentals/README.md) | Running an isolated Nginx container, port mapping, container lifecycle, writing a custom page inside the container | Completed |
| [Day 02 – Dockerfile & Image Optimization](Day-02-Dockerfile-Image-Optimization/README.md) | Writing a Dockerfile for a Go API, layer caching and `.dockerignore`, single-stage vs multi-stage builds, cutting the image from 426 MB to 6.63 MB | Completed |
| [Day 03 – IT Support Platform](Day-03-IT-Support-Platform/README.md) | A Go API on a user-defined bridge network with PostgreSQL 18, a named volume for the database, API testing with GET/POST, backup verification and a persistence test across container recreation | Completed |
| [Day 04 – Docker Compose](Day-04-Docker-Compose/README.md) | One compose file for the API and PostgreSQL: healthcheck-gated startup, `init.sql` for automatic schema, named volume persistence across a full stack recreate | Completed |
