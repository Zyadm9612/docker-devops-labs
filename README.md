# Docker & DevOps Labs

Hands-on Docker and DevOps labs, documented as I work through them: the commands I ran, the problems I hit in the lab environment, and the screenshots that go with each step.

## Technologies used

- Docker
- Nginx
- Go
- Red Hat Enterprise Linux 9 (lab VM)

## Repository structure

```text
docker-devops-labs/
├── README.md
├── Day-01-Docker-Fundamentals/
│   ├── README.md
│   └── screenshots/
└── Day-02-Dockerfile-Image-Optimization/
    ├── README.md
    └── screenshots/
```

## Completed labs

| Lab | Topic | Status |
| --- | --- | --- |
| [Day 01 – Docker Fundamentals](Day-01-Docker-Fundamentals/README.md) | Running an isolated Nginx container, port mapping, container lifecycle, writing a custom page inside the container | Completed |
| [Day 02 – Dockerfile & Image Optimization](Day-02-Dockerfile-Image-Optimization/README.md) | Writing a Dockerfile for a Go API, layer caching and `.dockerignore`, single-stage vs multi-stage builds, cutting the image from 426 MB to 6.63 MB | Completed |
