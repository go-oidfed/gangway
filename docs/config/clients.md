---
icon: material/account-multiple
---

# Clients Configuration

Downstream clients are configured in `clients.yaml`, a plain YAML list (no
wrapper key). Each client is a federation leaf entity with
`entity_id = {base_url}/clients/{id}` and is automatically registered at the
OPs (no explicit/static registration).

!!! info "Example"

    See `clients-example.yaml` in the repository for a commented example.

## Gangway-Specific Keys

| Key            | Type    | Default | Description                                                       |
|----------------|---------|---------|-------------------------------------------------------------------|
| `id`           | string  | —       | Short client id; `client_id = {base_url}/clients/{id}`            |
| `client_secret`| string  | —       | Secret for confidential clients                                   |
| `auth_method`  | string  | `none`  | How the RP authenticates to gangway's token endpoint: `none` \| `client_secret_basic` \| `client_secret_post` |
| `require_pkce` | boolean | `true`  | Whether PKCE (S256) is enforced for public clients. Ignored for confidential clients |
| `scopes`       | list    | —       | Scope gate enforced by gangway (also published as metadata `scope`) |

## OIDC Metadata Keys

Every other key is published as OpenID Relying Party metadata in the client's
entity configuration (`{base}/clients/{cid}/.well-known/openid-federation`)
and uses the OIDC metadata attribute names (`client_name`, `redirect_uris`,
`logo_uri`, `client_uri`, `subject_type`, ...). Arbitrary keys are published
as extra metadata.

Fields that get a default but can be configured per client:

| Key              | Default                                          |
|------------------|--------------------------------------------------|
| `response_types` | `[code]`                                         |
| `grant_types`    | `[authorization_code, refresh_token, device_code]`|
| `application_type` | `web`                                          |

## Fields Gangway Always Overrides

These must match what gangway actually does and cannot be configured per
client:

- `scope` (from the `scopes` gate)
- `token_endpoint_auth_method` (`private_key_jwt`)
- `jwks_uri`
- `client_registration_types` (`automatic`)

## Authentication to Gangway

Downstream authentication to gangway's token endpoint:

- `none` — public client; PKCE (S256) enforced at the authorization endpoint
  (unless `require_pkce: false`).
- `client_secret_basic` — HTTP Basic authentication with `client_secret`.
- `client_secret_post` — secret sent in the request body.

Gangway authenticates to the OP with `private_key_jwt` (client assertion)
using the client's OIDC keys.

## Example

??? file "clients.yaml"

    ```yaml
    - id: rp-1
      client_name: My RP
      client_secret: s3cret
      auth_method: client_secret_basic
      scopes: [openid, profile, email]
      redirect_uris:
        - https://rp-1.example/callback
      post_logout_redirect_uris:
        - https://rp-1.example/logged-out
      contacts:
        - ops@rp-1.example
      logo_uri: https://rp-1.example/logo.png
      client_uri: https://rp-1.example
      subject_type: public

    - id: rp-pub
      client_name: Public RP
      auth_method: none
      require_pkce: false
      scopes: [openid, email]
      redirect_uris:
        - https://rp-pub.example/callback
    ```

## The `aud` Caveat

Gangway accepts either the short id or the entity id URL as the downstream
`client_id` on its token, PAR, and device endpoints. The ID-token `aud` is
always the entity id URL, so an RP that uses the short id as its `client_id`
must tolerate `aud != client_id`.
