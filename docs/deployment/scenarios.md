---
title: Usage Scenarios
description: Scenarios for using Gangway and the requirements on the RP in each.
icon: material/map-marker-path
---

# Usage Scenarios

Gangway can connect a vanilla OIDC relying party to OpenID-Federated OPs in
different setups. Which scenario applies depends on how many OPs the RP
needs to reach and how dynamic that set is — the RP-side requirements are
largely the same, but the configuration differs.

In all scenarios:

- The RP only speaks standard OIDC; it needs **no federation support**.
- The RP configures gangway's
  [discovery document](endpoints.md#op-facing-translated-oidc)
  (`{base}/ops/{op}/.well-known/openid-configuration`) as its OIDC provider
  and sends its authorization, token, PAR, and device requests there.
- The RP registers as a client in `clients.yaml`; gangway handles the
  federation side (client entity, automatic registration at the OPs,
  `private_key_jwt` authentication) on the RP's behalf.

## Scenario 1: Connect an RP to One OP

The RP should use a single federated OP; there is no classic client
registration between the RP and the OP, and the RP does not support
OpenID-Federation.

**RP requirements:**

- Standard OIDC authorization code flow client.
- Uses the gangway discovery document for this one OP instead of a direct
  OP discovery URL.
- Tolerates `aud` = its entity id URL (see
  [Prerequisites](prerequisites.md#aud-tolerance)) or accept an entity url 
  as client id.

## Scenario 2: Connect an RP to a Finite Set of Known OPs

The RP should use a fixed, previously known set of federated OPs; no classic
registration between the RP and any of them, and the RP does not support
OpenID-Federation.

**RP requirements:**

- Standard OIDC authorization code flow client.
- Must be able to support users from multiple OPs.
- Must have a way to present the OP login options to the user who can 
  select one.
- The list of OPs must be statically configurable, or the RP must be able to 
  obtain the list of OPs from `/ops` or `/ops.json`.
- Tolerates `aud` = its entity id URL (see
  [Prerequisites](prerequisites.md#aud-tolerance)) or accept an entity url
  as client id.

## Scenario 3: Connect an RP to a Large or Dynamic Set of OPs

The RP should be able to reach a large, partially unknown, or dynamically
changing set of federated OPs; no classic registration, and the RP does not
support OpenID-Federation.

**RP requirements:**

- Standard OIDC authorization code flow client.
- Must be able to support users from multiple OPs.
- Must have a way to present the OP login options to the user who can
  select one.
- Must handle **OP selection dynamically** — e.g. fetch `/ops.json`. 
- Tolerates `aud` = its entity id URL (see
  [Prerequisites](prerequisites.md#aud-tolerance)) or accept an entity url
  as client id.
- Must tolerate that new OPs appear (and previously listed OPs disappear)
  over time, as discovery re-runs.

!!! warning "RP cannot handle multiple OPs?"

    All these scenarios assume the RP can work with several OPs behind one
    interface — e.g. by fetching `/ops.json` and pointing its requests at the
    chosen OP's gangway URLs. If the RP can only ever talk to **one single
    OP** but should reach more than one, gangway is not the right tool: it
    does not present a single unified OP facade to the RP with per-request OP
    selection. In that case a proper OIDC proxy must be used.
