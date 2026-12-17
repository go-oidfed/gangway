---
title: Endpoints
description: HTTP endpoints served by Gangway.
icon: material/api
---

# Endpoints

`{op}` is the configured alias (`federation.op_discovery.op_aliases`) or the
base64url-encoded OP entity id. `{cid}` is the client id.

## OP-Facing (Translated OIDC)

| Route                                              | Method    | Purpose                                          |
|----------------------------------------------------|-----------|--------------------------------------------------|
| `/ops`                                             | GET       | HTML list of supported OPs                       |
| `/ops.json`                                        | GET       | JSON list of supported OPs                       |
| `/ops/{op}/.well-known/openid-configuration`       | GET       | per-OP discovery document                        |
| `/ops/{op}/authorize`                              | GET, POST | translated authorization endpoint (JAR/PAR)      |
| `/ops/{op}/token`                                  | POST      | translated token endpoint                        |
| `/ops/{op}/device_authorization`                   | POST      | translated device authorization endpoint         |
| `/ops/{op}/par`                                    | POST      | translated pushed authorization request endpoint |

## Client-Facing (Federation)

| Route                                              | Method | Purpose                                          |
|----------------------------------------------------|--------|--------------------------------------------------|
| `/clients/{cid}/.well-known/openid-federation`     | GET    | client entity configuration                      |
| `/clients/{cid}/oidc-jwks`                         | GET    | client OIDC public keys                          |
| `/.well-known/openid-federation`                   | GET    | gangway IA entity configuration (Lighthouse)     |
| `/clients/fetch?sub=...`                           | GET    | subordinate statement (fetch, Lighthouse)        |
| `/clients`                                         | GET    | subordinate listing (Lighthouse)                 |

## Notes

- Endpoints that need translation are rewritten to gangway URLs in the
  per-OP discovery document; everything else (userinfo, jwks, introspection,
  revocation, logout, check_session_iframe) points directly at the upstream
  OP.
- The `issuer` in the per-OP discovery document stays the real OP issuer,
  while the document is served under `{base}/ops/{op}/...`. Spec-strict OIDC
  RPs that require the discovery URL host to equal the issuer will reject
  this.
- Gangway does not mint tokens; token responses are the real OP tokens
  passed through.
