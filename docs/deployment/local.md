---
title: Running Locally
description: Build and run Gangway from source.
icon: material/console
---

# Running Locally

## Build

```sh
go build -o gangway ./cmd/gangway
```

!!! note "CGO"

    CGO must be enabled when the go-oidfed library's PKCS#11 KMS is used.
    The static build used for the Docker image is
    `CGO_ENABLED=1 go build -ldflags="-linkmode external -extldflags=-static"`.

## Run

```sh
gangway -config config.yaml -clients clients.yaml
```

Flags:

- `-config` path to the config file (default `config.yaml`)
- `-clients` path to the clients file (default `clients.yaml`)

## Prerequisites

- `server.base_url` must be set in `config.yaml`.
- `federation.trust_anchors` must not be empty.
- `signing.key_storage` must point to a writable directory; keys are created
  there on first start.

The gangway IA must be enrolled/covered by the upstream trust anchor so OPs
can resolve the client trust chains.
