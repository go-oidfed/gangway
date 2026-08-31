// Package oidcconst holds OIDC/OAuth and route constants that are shared
// across multiple gangway packages. Constants used by a single package live in
// that package instead.
package oidcconst

// Client authentication methods. private_key_jwt is provided by the go-oidfed
// library (oidfedconst.AuthMethodPrivateKeyJWT).
const (
	AuthMethodNone              = "none"
	AuthMethodClientSecretBasic = "client_secret_basic"
	AuthMethodClientSecretPost  = "client_secret_post"
)

// DefaultRSAKeyLen is the RSA key length used for generated signing keys.
const DefaultRSAKeyLen = 2048

// Route paths shared across packages.
const (
	// ClientsPath is the path prefix under which client entities live.
	ClientsPath = "/clients"
	// OIDCJWKSSuffix is the path suffix of a client's OIDC public keys.
	OIDCJWKSSuffix = "/oidc-jwks"
)
