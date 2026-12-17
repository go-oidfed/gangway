---
icon: material/file-cog
---

# Gangway Configuration

These options are set in `config.yaml` and require a restart to change.

!!! info "Example"

    See `config-example.yaml` in the repository for a fully commented example
    covering every option.

## Configuration Sections

- [Server](#server)
- [Logging](#logging)
- [Cache](#cache)
- [Federation](#federation)
- [Signing](#signing)

## `server`

### `addr`
<span class="badge badge-purple" title="Value Type">string</span>
<span class="badge badge-blue" title="Default Value">`:8080`</span>
<span class="badge badge-green" title="If this option is required or optional">optional</span>

Address the HTTP server listens on, e.g. `:8080` or `127.0.0.1:8080`.

??? file "config.yaml"

    ```yaml
    server:
      addr: :8080
    ```

### `base_url`
<span class="badge badge-purple" title="Value Type">string</span>
<span class="badge badge-red" title="Required">required</span>

External URL of this gangway instance. The gangway intermediate authority
entity id defaults to this value.

??? file "config.yaml"

    ```yaml
    server:
      base_url: https://gangway.example.com
    ```

### `path_prefix`
<span class="badge badge-purple" title="Value Type">string</span>
<span class="badge badge-blue" title="Default Value">`/`</span>
<span class="badge badge-green" title="If this option is required or optional">optional</span>

Path prefix gangway is served under, when running behind a reverse proxy that
strips or mounts a prefix.

### `tls`

under `server`

| Option   | Type    | Default | Description                    |
|----------|---------|---------|--------------------------------|
| enabled  | boolean | `false` | Serve TLS directly             |
| cert     | string  | `""`    | Path to the TLS certificate    |
| key      | string  | `""`    | Path to the TLS private key    |

## `logging`

### `internal`

under `logging`

| Option        | Type    | Default    | Description                                        |
|---------------|---------|------------|----------------------------------------------------|
| level         | string  | `info`     | `trace` \| `debug` \| `info` \| `warn` \| `error` \| `fatal` \| `panic` |
| dir           | string  | `""`       | Directory for log files (created if missing); empty disables file logging |
| stderr        | boolean | `true`     | Also log to stderr                                 |
| stderr_format | string  | `console`  | `console` \| `json` (format for stderr output)     |
| dir_format    | string  | `json`     | `console` \| `json` (format for file output)       |

### `access`

under `logging`

| Option | Type    | Default | Description                                          |
|--------|---------|---------|------------------------------------------------------|
| dir    | string  | `""`    | Directory for access log files (created if missing)  |
| stderr | boolean | `false` | Also log access lines to stderr                      |

## `cache`

### `type`
<span class="badge badge-purple" title="Value Type">string</span>
<span class="badge badge-blue" title="Default Value">`memory`</span>
<span class="badge badge-green" title="If this option is required or optional">optional</span>

Cache backend: `memory` or `redis`.

### `redis`

under `cache`

| Option   | Type    | Default | Description                  |
|----------|---------|---------|------------------------------|
| addr     | string  | —       | Redis address (`host:port`)  |
| username | string  | `""`    | Redis ACL username           |
| password | string  | `""`    | Redis password               |
| db       | integer | `0`     | Redis logical database index |

Used when `cache.type` is `redis`.

### `max_lifetime`
<span class="badge badge-purple" title="Value Type">duration</span>
<span class="badge badge-blue" title="Default Value">`1h`</span>
<span class="badge badge-green" title="If this option is required or optional">optional</span>

Optional clamp for cache entry lifetimes (see
[Duration Values](index.md#duration-values)).

## `federation`

### `entity_id`
<span class="badge badge-purple" title="Value Type">string</span>
<span class="badge badge-blue" title="Default Value">`server.base_url`</span>
<span class="badge badge-green" title="If this option is required or optional">optional</span>

Entity id of the gangway intermediate authority.

### `authority_hints`
<span class="badge badge-purple" title="Value Type">list of strings</span>
<span class="badge badge-green" title="If this option is required or optional">optional</span>

Authority hints of the gangway IA. The IA must be covered by these to be
trusted by the OPs.

### `trust_anchors`
<span class="badge badge-purple" title="Value Type">list</span>
<span class="badge badge-red" title="Required">required</span>

Trust anchors gangway discovers OPs across. Each entry supports:

| Option                | Type    | Description                                    |
|-----------------------|---------|------------------------------------------------|
| entity_id             | string  | Trust anchor entity id                         |
| jwks_file             | string  | Optional, for persistence                      |
| enable_jwks_update    | boolean | Periodically fetch the TA's JWKS               |
| key_poll_interval     | duration| JWKS polling interval                          |

??? file "config.yaml"

    ```yaml
    federation:
      trust_anchors:
        - entity_id: https://ta.example.com
          enable_jwks_update: true
          key_poll_interval: 1h
    ```

### `op_discovery`

under `federation`

| Option                           | Type     | Default | Description                                            |
|----------------------------------|----------|---------|--------------------------------------------------------|
| use_entity_collection_endpoint   | boolean  | `true`  | Use the trust anchor's entity collection endpoint when available, otherwise collect OPs locally |
| use_resolve_endpoint             | boolean  | `true`  | Resolve OP metadata through federation resolve endpoints when available |
| entity_collection_interval       | duration | `5m`    | Interval between entity collection runs                |
| required_op_trust_marks          | list     | `[]`    | Only expose OPs carrying these trust marks             |
| excluded_ops                     | list     | `[]`    | Entity ids of OPs never to expose                      |
| op_aliases                       | map      | `{}`    | Readable aliases for `/ops/{alias}`                    |

## `signing`

### `key_storage`
<span class="badge badge-purple" title="Value Type">string</span>
<span class="badge badge-red" title="Required">required</span>

Directory where signing keys are stored.

### `federation` / `oidc`

Signing configuration for the two key types:

- `federation` — IA + client federation signing keys (entity statements).
- `oidc` — client OIDC signing keys (request objects, client assertions).

| Option       | Type     | Default (federation) | Default (oidc)      | Description                          |
|--------------|----------|----------------------|---------------------|--------------------------------------|
| algs         | list     | `[ES512]`            | `[ES512, RS256]`    | Supported signing algorithms         |
| default_alg  | string   | `ES512`              | `ES512`             | Default signing algorithm            |
| rsa_key_len  | integer  | `2048`               | `2048`              | RSA modulus length for `RS*` algs (minimum 2048) |
| key_rotation | —        | disabled             | disabled            | Key rotation config, see below       |

`key_rotation` options:

| Option   | Type     | Default | Description                                   |
|----------|----------|---------|-----------------------------------------------|
| enabled  | boolean  | `false` | Enable key rotation                           |
| interval | duration | `30d`   | Rotation interval                             |
| overlap  | duration | `1h`    | Time old keys remain valid after rotation     |
