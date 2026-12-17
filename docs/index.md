---
title: Gangway
---

# Gangway - A Federated OIDC Relying-Party Proxy

  ![Logo](./assets/logo.svg){ width="300" loading=lazy align=left }

Gangway gives *vanilla* OIDC Relying Parties access to OpenID-Federated OPs:
it acts as a transparent OIDC / OpenID-Federation proxy that handles the
federation complexity — OP discovery, trust-chain resolution, client
entities, request objects, and client authentication — on behalf of the
downstream RPs.

Gangway embeds [Lighthouse](https://github.com/go-oidfed/lighthouse) as a
library and acts as a lightweight intermediate authority for its clients.
It is built on the
[go-oidfed library](https://github.com/go-oidfed/lib).

## Getting Started

<div class="grid cards" markdown>

-   :material-cog:{ .lg .middle } **Configuration**

    ---

    Configure Gangway via `config.yaml` and `clients.yaml`.

    [:octicons-arrow-right-24: Configuration Guide](config/index.md)

-   :material-rocket-launch:{ .lg .middle } **Deployment**

    ---

    Run Gangway locally or deploy it with Docker.

    [:octicons-arrow-right-24: Deployment](deployment/index.md)

-   :material-map-marker-path:{ .lg .middle } **Usage Scenarios**

    ---

    Connect an RP to one OP, a known set of OPs, or a large dynamic set of
    OPs — and how to configure each.

    [:octicons-arrow-right-24: Usage Scenarios](deployment/scenarios.md)

</div>

## How It Works

- Gangway discovers OPs across the configured trust anchors and publishes a
  list at `/ops` (HTML) and `/ops.json` (JSON).
- Every supported OP gets a discovery document at
  `/ops/{op}/.well-known/openid-configuration`. Endpoints that need
  translation are rewritten to gangway URLs; everything else points directly
  at the upstream OP.
- Gangway proxies only: `authorize` (signs request objects, optionally PAR),
  `token`, `device_authorization`, and `par`. It translates downstream client
  authentication into `private_key_jwt` for the OP and enforces per-client
  scope restrictions.
- Tokens are the real OP tokens (transparent passthrough); gangway does not
  mint tokens.

Trust topology:

```mermaid
flowchart LR
    client["Downstream client<br/>({base}/clients/{cid})"] --> gw["Gangway IA<br/>({base})"] --> ta["Trust Anchor"]
```

Each downstream client is a federation leaf entity. Gangway signs the
client's entity configuration with the client's federation keys, enrolls it
in the embedded Lighthouse (which issues subordinate statements served at
`{base}/clients/fetch?sub=...`), and publishes the OIDC keys at
`{base}/clients/{cid}/oidc-jwks`.
