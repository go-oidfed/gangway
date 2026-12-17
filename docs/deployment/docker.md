---
title: Docker
description: Run Gangway with the official Docker image.
icon: material/docker
---

# Docker Deployment

Multi-arch images (linux/amd64, linux/arm64) are published to
[`oidfed/gangway`](https://hub.docker.com/r/oidfed/gangway) on push to `main`
and on version tags.

## Quick Start

```sh
docker run -p 8080:8080 \
  -v ./config.yaml:/data/config.yaml:ro \
  -v ./clients.yaml:/data/clients.yaml:ro \
  -v ./keys:/data/gangway/keys \
  oidfed/gangway
```

The image is a distroless `nonroot` image; the working directory is `/data`,
where gangway looks for `config.yaml` and `clients.yaml` by default. Key
material should live in a persistent volume.

## Docker Compose

??? file "docker-compose.yaml"

    ```yaml
    services:
      gangway:
        image: oidfed/gangway:latest
        restart: unless-stopped
        ports:
          - "8080:8080"
        volumes:
          - ./config.yaml:/data/config.yaml:ro
          - ./clients.yaml:/data/clients.yaml:ro
          - ./keys:/data/gangway/keys
    ```

## Custom Config Paths

Config and clients file paths can be overridden via command line flags after
the image name:

```sh
docker run -v ./config:/etc/gangway:ro \
  oidfed/gangway \
  -config /etc/gangway/config.yaml \
  -clients /etc/gangway/clients.yaml
```

## Building the Image Locally

```sh
docker build -t gangway .
```

The build is a two-stage Dockerfile: a CGO-enabled static Go build stage, and
a `gcr.io/distroless/static-debian12:nonroot` runtime stage.
