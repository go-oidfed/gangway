---
title: Prerequisites & Caveats
description: What an RP needs to support in order to use Gangway, and caveats to consider.
icon: material/clipboard-check
---

# Prerequisites & Caveats

## What a Downstream RP Must Support

Gangway speaks standard OIDC to the downstream RP, but the RP must be able to
work with the following:

### Authentication Options

The RP must authenticate to gangway's token endpoint using one of:

| `auth_method`         | Requirement                                                         |
|-----------------------|---------------------------------------------------------------------|
| `none`                | Public client; PKCE (S256) is enforced unless `require_pkce: false` |
| `client_secret_basic` | A shared secret (HTTP Basic)                                        |
| `client_secret_post`  | A shared secret (request body)                                      |

Gangway authenticates to the OP with `private_key_jwt` on the RP's behalf —
the RP needs no federation or signing capability itself.

### `aud` Tolerance

Gangway accepts either the short client id or the full entity id URL as the
downstream `client_id` on its token, PAR, and device endpoints. The ID-token
`aud` is always the entity id URL, so an RP that uses the short id as its
`client_id` must tolerate `aud != client_id`.

### Issuer/Host Mismatch

The per-OP discovery document is served under
`{base}/ops/{op}/.well-known/openid-configuration` while `issuer` stays the
real OP issuer. Spec-strict OIDC RPs that require the discovery URL host to
equal the issuer will reject this.
