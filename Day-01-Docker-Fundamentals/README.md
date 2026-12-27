# Day 01 – Docker Fundamentals

## Overview & Scenario

I worked as a DevOps Engineer tasked with deploying an isolated Nginx web server using Docker, without installing Nginx directly on the host machine. Everything the web server needed, the binary, the configuration and the default content, came from the container image, so the host stayed clean.

## Technologies

Docker, Nginx.

## Implementation

| Command | What it does |
| --- | --- |
| `docker images` | Lists the images available locally. |
| `docker ps -a` | Lists every container, including the ones that have stopped. |
| `docker run -d -p 8081:80 --name company-test nginx` | Creates and starts a container named `company-test` from the Nginx image, detached, with container port 80 published on host port 8081. |
| `docker exec -it company-test bash` | Opens an interactive shell inside the running container, without changing the image. |
| `docker rm -f company-web0` | Force-removes a container. `company-web0` was the first container of this lab. |

The same session also covered `docker pull nginx`, `docker ps`, `docker logs`, `docker inspect`, `docker history` and `docker stop` / `docker start`. No screenshot was captured for those.

## Custom page challenge

Inside the container, the default Nginx page was replaced with a custom one:

```bash
echo "<h1>Company Production Server</h1>" > /usr/share/nginx/html/index.html
```

The container serves whatever is in that directory. The change lives in the container's writable layer, not in the image, so it goes away with the container: the lab container was removed and recreated as `company-test` afterwards, and the last screenshot shows the default Nginx welcome page again.

## Key concepts

- **Images vs containers**: an image is the read-only template; a container is a running instance of it.
- **Image layers**: each Dockerfile instruction adds a layer, and layers are shared and cached between images.
- **Writable container layer**: every container gets its own thin writable layer on top of the image, which is why the container can be modified without touching the image.
- **Port mapping**: `-p 8081:80` publishes container port 80 on host port 8081; the container's own port stays 80.
- **Container lifecycle**: created, running, stopped and removed, with `docker ps -a` as the view of every state.

## Troubleshooting

Jenkins was already listening on host port 8080, so publishing the container on 8080 failed. Nginx container port 80 was mapped to host port 8081 instead:

```bash
-p 8081:80
```

The site was then reachable at `http://localhost:8081`.

## Architecture

```mermaid
flowchart LR
    A[Browser] -->|localhost:8081| B[Docker Engine]
    B --> C[Nginx container<br/>port 80]
```

## Screenshots

![Docker daemon and registry checks](screenshots/01-docker-daemon-and-registry-checks.jpg)
*Docker daemon and registry checks:* service logs after start, connectivity checks to the Docker registry, and the first image pull.

![docker ps -a and docker images](screenshots/02-docker-ps-and-images.jpg)
*docker ps -a and docker images:* run in the lab terminal.

![docker ps -a](screenshots/03-docker-ps-a-existing-containers.jpg)
*docker ps -a:* listing the containers left from earlier labs.

![Docker daemon restarted](screenshots/04-docker-daemon-restart.jpg)
*Docker daemon restarted:* after editing its systemd override, then docker ps -a.

![Jenkins on port 8080](screenshots/05-jenkins-on-port-8080.jpg)
*Jenkins on port 8080:* the reason Nginx was published on 8081.

![The container serving Nginx](screenshots/06-nginx-on-localhost-8081.jpg)
*The container serving Nginx:* at http://localhost:8081.

![Inside the container](screenshots/07-container-shell-and-custom-page.jpg)
*Inside the container:* reading the default index.html, writing the custom page with echo (vim is not installed in the image), then removing company-web0 and starting company-test.

![The site after recreating the container](screenshots/08-nginx-after-recreate.jpg)
*The site after recreating the container:* at http://localhost:8081, serving the default Nginx page.

## Key takeaways

- The host never needed Nginx installed; the image carried everything the web server needed.
- Port publishing is the only thing that makes a container reachable, and a busy host port is the first thing to check when it isn't.
- `docker exec` is how a running container gets inspected and changed without rebuilding the image.
- A change made inside a container lives in its writable layer, so removing the container throws it away.
- `docker ps -a` is the honest view of the lifecycle; running containers alone hide the stopped ones.
