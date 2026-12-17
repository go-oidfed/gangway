---
title: Prerequisites & Caveats
description: What an RP needs to support in order to use Gangway, and caveats to consider.
icon: material/clipboard-check
---

# Prerequisites & Caveats

## What an OP Must Support

The OP must participate in the federation gangway is configured for and
support the OpenID-Federation mechanisms gangway relies on:

- **OpenID-Federation** — the OP must be a federation entity resolvable under
  one of the configured trust anchors, with a valid trust chain to it.
- **Automatic client registration** — the OP must accept federation-based
  automatic client registration
  (`client_registration_types: [automatic]`); there is no classic/static
  client registration between gangway's clients and the OP.
- **`private_key_jwt` client authentication** — gangway authenticates its
  clients to the OP with client assertions signed with the client's OIDC
  keys.
- **Signed request objects (JAR)** — gangway sends the authorization request
  as a signed request object on behalf of its clients; optionally PAR, if the
  OP offers a pushed authorization request endpoint.
- **The proxied flows** — the authorization code flow (and, if used, the
  device authorization flow), served at the endpoints gangway translates:
  `authorize`, `token`, `device_authorization`, and `par`.
- **PKCE (S256)** — enforced by gangway for public clients, so the OP must
  accept it (but could be disabled).

## What the Trust Authority Must Support

The trust anchor (and any intermediate authorities on the path) must:

- **Cover the gangway IA** — the gangway intermediate authority must be
  enrolled in the federation: it lists the trust anchor in
  `federation.authority_hints`, and the trust anchor (or a covered
  intermediate) must issue a subordinate statement for it, so OPs can resolve
  the client trust chains.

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
