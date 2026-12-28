# Day 02 – Dockerfile & Image Optimization

## Overview

Day 01 ran an image someone else built; Day 02 builds one. This is a small IT Support Ticket API written in Go and containerized with a hand-written Dockerfile. I built it twice: `it-support-api:v1` is single-stage and carries the whole Go toolchain with the app; `it-support-api:v2` is multi-stage and ships only the compiled binary. Same application, same responses: **426 MB down to 6.63 MB, a 98.44% reduction.**

## Project structure

```text
it-support-api/            # build context, on the lab VM
├── app/{main.go, go.mod}
├── Dockerfile
└── .dockerignore

Day-02-Dockerfile-Image-Optimization/
├── README.md
└── screenshots/
```

## Dockerfile instructions

| Instruction | Role in this build |
| --- | --- |
| `FROM` | Base image. The builder stage starts from `golang:1.28-rc-alpine`, which already carries the Go toolchain. |
| `WORKDIR` | Working directory inside the image (`/app`); later instructions run from there. |
| `COPY` | Files from the build context into the image: `COPY app/go.mod ./`, then `COPY app/main.go ./`. |
| `RUN` | Runs at build time. Here it compiles a static binary: `CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./main.go`. |
| `CMD` | Default command when none is given on the command line. These containers run `/server`, as the `COMMAND` column of `docker ps` shows. |
| `EXPOSE` | Documents the port the app listens on inside the container. The API listens on 8080. |
| `ENTRYPOINT` | Fixed executable of the image; arguments passed to `docker run` are appended to it instead of replacing it. |

## Layer caching and .dockerignore

Docker caches each layer and reuses it while the instruction and the files it copies stay unchanged. Copying `go.mod` before the source is what makes that pay: dependencies cache separately from the code, so editing `main.go` does not send the build back to the module download. The second build shows it: `WORKDIR`, both `COPY` steps and the `RUN` step all come back as `CACHED`. `.dockerignore` keeps files out of the build context, so they never become a layer and never invalidate the cache. The build log shows Docker loading it: `[internal] load .dockerignore`.

## Single-stage vs multi-stage

**Single stage (`v1`)**: one `FROM`, one filesystem. The Go toolchain, the module cache and the source stay in the final image next to the binary: 426 MB.

**Multi stage (`v2`)**: a builder stage compiles the binary, then a second stage copies only the result across with `COPY --from=builder /out/server /server`. The compiler, the module cache and the source never reach the final image: 6.63 MB.

## CMD vs ENTRYPOINT

- `CMD` is a default: `docker run <image> <command>` replaces it.
- `ENTRYPOINT` is the executable: arguments you pass are appended to it, so the container always runs that program.
- A common pairing is `ENTRYPOINT ["/server"]` with `CMD ["--port", "8080"]`: fixed binary, overridable flags.

## Build and run

```bash
docker build -t it-support-api:v2 .
docker run -d -p 8082:8080 --name it-tickets it-support-api:v2
```

`-p 8082:8080` publishes host port 8082 onto container port 8080: the API keeps listening on 8080 inside and is reached on 8082 from the host, which is why it logs `IT Support API running on port 8080`.

## API testing

```bash
curl http://localhost:8082/tickets
```

| id | title | status |
| --- | --- | --- |
| 1 | Network is down | Open |
| 2 | Printer not working | Open |

The same endpoint in the browser at `http://localhost:8082/tickets` returned the same two tickets, so the multi-stage image serves the API from the compiled binary alone.

## Results

| Metric | Single-stage (`v1`) | Multi-stage (`v2`) |
| --- | --- | --- |
| Image size | 426 MB | 6.63 MB (-98.44%) |
| API test | not recorded | Successful |

Sizes are the container virtual sizes from `docker ps -s`; `docker images` reports 535 MB and 9.52 MB for the same two images.

## Key learnings

- Most of a single-stage Go image is the toolchain, not the application: multi-stage removed 419 MB of it.
- Instruction order is a performance decision: dependencies before source keeps the expensive layers cached.
- The builder flagged a lowercase `FROM` (`ConsistentInstructionCasing`, line 6); casing is worth keeping consistent.

## Screenshots

![Single-stage container running](screenshots/01-single-stage-container-run.jpg)
*Single-stage container:* `docker ps -a` with `support-api` from `it-support-api:v1`, and its logs showing the API on port 8080.

![Local images](screenshots/02-docker-images-single-vs-multi.jpg)
*Local images:* `docker images` with `it-support-api:v1` and `it-support-api:v2` side by side.

![Multi-stage build and test](screenshots/03-multi-stage-build-and-run.jpg)
*Multi-stage build:* build output with cached layers, `docker run` on 8082, and `curl` returning the tickets.

![API in the browser](screenshots/04-api-response-in-browser.jpg)
*API in the browser:* `http://localhost:8082/tickets` served by the multi-stage container.

![Image size comparison](screenshots/05-image-size-comparison.jpg)
*Image size comparison:* `docker ps -s` showing 426 MB for `support-api` and 6.63 MB for `it-tickets`.
