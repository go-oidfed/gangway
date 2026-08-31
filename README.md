# Gangway

A transparent OIDC / OpenID-Federated relying-party proxy. Gangway gives *vanilla*
OIDC RPs access to OpenID-Federated OPs: it handles the federation complexity
(OP discovery, trust-chain resolution, client entities, request objects, client
authentication) on behalf of the downstream RPs.

Gangway embeds [Lighthouse](https://github.com/go-oidfed/lighthouse) as a
library and acts as a lightweight intermediate authority for its clients.

## How it works

- Gangway discovers OPs across the configured trust anchors and publishes a list
  at `/ops` (HTML) and `/ops.json` (JSON).
- Every supported OP gets a discovery document at
  `/ops/{op}/.well-known/openid-configuration`. Endpoints that need translation
  are rewritten to gangway URLs; everything else points directly at the upstream
  OP.
- Gangway proxies only: `authorize` (signs request objects, optionally PAR),
  `token`, `device_authorization`, and `par`. It translates downstream client
  authentication into `private_key_jwt` for the OP and enforces per-client scope
  restrictions.
- Tokens are the real OP tokens (transparent passthrough); gangway does not mint
  tokens.

Trust topology:

```
client ({base}/clients/{cid})  ->  gangway IA ({base})  ->  trust anchor
```

Each downstream client is a federation leaf entity. Gangway signs the client's
entity configuration with the client's federation keys, enrolls it in the
embedded Lighthouse (which issues subordinate statements served at
`{base}/clients/fetch?sub=...`), and publishes the OIDC keys at
`{base}/clients/{cid}/oidc-jwks`.

## Configuration

Two files:

- `config.yaml` — server, logging, cache, federation (entity id, authority hints,
  trust anchors, OP discovery), signing (algs, RSA key length, rotation).
- `clients.yaml` — a plain list of downstream clients; every non-gangway key is
  published as OpenID Relying Party metadata in the client's entity
  configuration.

See `config-example.yaml` and `clients-example.yaml`.

## Running

```sh
gangway -config config.yaml -clients clients.yaml
```

Flags:

- `-config` path to the config file (default `config.yaml`)
- `-clients` path to the clients file (default `clients.yaml`)

Build:

```sh
go build -o gangway ./cmd/gangway
```

## Endpoints

| Route                                              | Purpose                                          |
|----------------------------------------------------|--------------------------------------------------|
| `GET /ops`                                         | HTML list of supported OPs                       |
| `GET /ops.json`                                    | JSON list of supported OPs                       |
| `GET /ops/{op}/.well-known/openid-configuration`   | per-OP discovery document                        |
| `GET/POST /ops/{op}/authorize`                     | translated authorization endpoint (JAR/PAR)      |
| `POST /ops/{op}/token`                             | translated token endpoint                        |
| `POST /ops/{op}/device_authorization`              | translated device authorization endpoint         |
| `POST /ops/{op}/par`                               | translated pushed authorization request endpoint |
| `GET /clients/{cid}/.well-known/openid-federation` | client entity configuration                      |
| `GET /clients/{cid}/oidc-jwks`                     | client OIDC public keys                          |
| `GET /.well-known/openid-federation`               | gangway IA entity configuration (Lighthouse)     |
| `GET /clients/fetch?sub=...`                       | subordinate statement (fetch, Lighthouse)        |
| `GET /clients`                                     | subordinate listing (Lighthouse)                 |

`{op}` is the configured alias (`federation.op_discovery.op_aliases`) or the
base64url-encoded OP entity id. `{cid}` is the client id.

## Clients

Each client is a federation leaf with `entity_id = {base_url}/clients/{id}` and
automatic client registration at the OPs (no explicit/static registration).

Gangway accepts either the short id or the entity id URL as the downstream
`client_id` on its token, PAR, and device endpoints. The ID-token `aud` is
always the entity id URL, so an RP that uses the short id as its `client_id`
must tolerate `aud != client_id`.

Downstream authentication to gangway's token endpoint: `none` (public client,
PKCE enforced), `client_secret_basic`, or `client_secret_post`. For public
clients (`none`), PKCE (S256) is enforced at the authorization endpoint; set
`require_pkce: false` on the client to allow public clients to skip PKCE.
Gangway authenticates to the OP with `private_key_jwt` (client assertion) using
the client's OIDC keys.

## Notes & limitations

- The per-OP discovery document is served under `{base}/ops/{op}/...` while
  `issuer` stays the real OP issuer. Spec-strict OIDC RPs that require the
  discovery URL host to equal the issuer will reject this.
- userinfo, jwks, introspection, revocation, logout, and check_session_iframe are
  not proxied; their upstream URLs are exposed directly in the discovery
  document.
- The gangway IA must be enrolled/covered by the upstream trust anchor so OPs can
  resolve client chains.
- No database: all state is in memory (config-driven) plus the lib cache
  (in-memory or Redis).

## License

MIT
