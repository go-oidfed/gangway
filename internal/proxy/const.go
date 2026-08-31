package proxy

// OAuth/OIDC request and response parameter names used by the proxied
// endpoints.
const (
	paramClientID            = "client_id"
	paramClientSecret        = "client_secret"
	paramRedirectURI         = "redirect_uri"
	paramScope               = "scope"
	paramResponseType        = "response_type"
	paramState               = "state"
	paramNonce               = "nonce"
	paramCodeChallenge       = "code_challenge"
	paramCodeChallengeMethod = "code_challenge_method"
	paramCodeVerifier        = "code_verifier"
	paramGrantType           = "grant_type"
	paramRequestURI          = "request_uri"
	paramRequest             = "request"
	paramClientAssertion     = "client_assertion"
	paramClientAssertionType = "client_assertion_type"
	paramAud                 = "aud"
)

// Authorization request parameters passed through to the OP unchanged.
const (
	paramPrompt    = "prompt"
	paramUILocales = "ui_locales"
	paramLoginHint = "login_hint"
	paramMaxAge    = "max_age"
	paramACRValues = "acr_values"
	paramClaims    = "claims"
	paramDisplay   = "display"
)

// OAuth/OIDC error response field names.
const (
	oauthErrorKey            = "error"
	oauthErrorDescriptionKey = "error_description"
)

const (
	responseTypeCode             = "code"
	codeChallengeMethodS256      = "S256"
	errorInvalidScope            = "invalid_scope"
	errorUnsupportedResponseType = "unsupported_response_type"
)

// Fiber route parameter names.
const (
	routeParamOP  = "op"
	routeParamCID = "cid"
)
