package proxy

import (
	"crypto/subtle"
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	oidfed "github.com/go-oidfed/lib"
	"github.com/go-oidfed/lib/oidfedconst"
	"github.com/gofiber/fiber/v2"

	"github.com/go-oidfed/gangway/internal/entity"
	"github.com/go-oidfed/gangway/internal/logger"
	"github.com/go-oidfed/gangway/internal/oidcconst"
)

// authParam returns a parameter value from the query string (GET) or the
// form body (POST), as used by OIDC authorization requests.
func authParam(ctx *fiber.Ctx, key string) string {
	if v := ctx.Query(key); v != "" {
		return v
	}
	return ctx.FormValue(key)
}

// downstreamClientID determines the downstream client_id from the request,
// either the form field or HTTP basic auth credentials.
func downstreamClientID(ctx *fiber.Ctx) string {
	if id := ctx.FormValue(paramClientID); id != "" {
		return id
	}
	if auth := ctx.Get(fiber.HeaderAuthorization); strings.HasPrefix(auth, "Basic ") {
		if id, _, ok := parseBasicAuth(auth); ok {
			return id
		}
	}
	return ""
}

// oidcError writes an OAuth/OIDC error response.
func oidcError(ctx *fiber.Ctx, status int, code, description string) error {
	ctx.Status(status)
	return ctx.JSON(
		map[string]string{
			oauthErrorKey:            code,
			oauthErrorDescriptionKey: description,
		},
	)
}

// resolveOP resolves the OP metadata for the given route alias.
func (a *App) resolveOP(ctx *fiber.Ctx, alias string) (*oidfed.OpenIDProviderMetadata, bool) {
	entityID, ok := a.registry.EntityIDFor(alias)
	if !ok {
		_ = oidcError(ctx, fiber.StatusNotFound, oidfed.NotFound, "unknown OP")
		return nil, false
	}
	opm, err := a.registry.ResolveOP(entityID)
	if err != nil {
		_ = oidcError(ctx, fiber.StatusBadRequest, oidfed.InvalidRequest, "OP could not be resolved")
		return nil, false
	}
	return opm, true
}

// lookupClient finds the client entity by the downstream client_id.
func (a *App) lookupClient(ctx *fiber.Ctx, clientID string) *entity.ClientEntity {
	if clientID == "" {
		_ = oidcError(ctx, fiber.StatusUnauthorized, oidfed.InvalidClient, "missing client_id")
		return nil
	}
	client := a.entities.Lookup(clientID)
	if client == nil {
		_ = oidcError(ctx, fiber.StatusUnauthorized, oidfed.InvalidClient, "unknown client_id")
		return nil
	}
	return client
}

// checkScopes verifies the requested scope is a subset of the client's allowed
// scopes. An empty request scope is rejected.
func checkScopes(ctx *fiber.Ctx, client *entity.ClientEntity, scope string) bool {
	requested := strings.Fields(scope)
	if len(requested) == 0 {
		_ = oidcError(ctx, fiber.StatusBadRequest, errorInvalidScope, "no scope requested")
		return false
	}
	allowed := make(map[string]bool, len(client.Config().Scopes))
	for _, s := range client.Config().Scopes {
		allowed[s] = true
	}
	for _, s := range requested {
		if !allowed[s] {
			_ = oidcError(ctx, fiber.StatusBadRequest, errorInvalidScope, "requested scope not allowed")
			return false
		}
	}
	return true
}

// checkRedirectURI verifies the redirect_uri is registered for the client.
func checkRedirectURI(ctx *fiber.Ctx, client *entity.ClientEntity, redirectURI string) bool {
	if slices.Contains(client.Config().RedirectURIS, redirectURI) {
		return true
	}
	_ = oidcError(ctx, fiber.StatusBadRequest, oidfed.InvalidRequest, "redirect_uri is not registered for this client")
	return false
}

// isPublicClient reports whether the downstream client has no credentials.
func isPublicClient(client *entity.ClientEntity) bool {
	return client.Config().AuthMethod == oidcconst.AuthMethodNone
}

// clientIDMatches reports whether the presented client_id is valid for the
// client. Both the short id and the entity id URL are accepted, mirroring
// Manager.Lookup.
func clientIDMatches(client *entity.ClientEntity, presented string) bool {
	return presented == client.Config().ID || presented == client.EntityID()
}

// authenticateDownstreamClient authenticates the downstream RP against the
// proxy according to the client's configured token endpoint auth method.
func authenticateDownstreamClient(
	ctx *fiber.Ctx,
	client *entity.ClientEntity,
	formClientID string,
) bool {
	method := client.Config().AuthMethod
	switch method {
	case oidcconst.AuthMethodNone:
		if !clientIDMatches(client, formClientID) {
			_ = oidcError(ctx, fiber.StatusUnauthorized, oidfed.InvalidClient, "client_id mismatch")
			return false
		}
		return true
	case oidcconst.AuthMethodClientSecretBasic:
		auth := ctx.Get(fiber.HeaderAuthorization)
		gotID, gotSecret, ok := parseBasicAuth(auth)
		if !ok || !clientIDMatches(client, gotID) {
			_ = oidcError(ctx, fiber.StatusUnauthorized, oidfed.InvalidClient, "invalid client credentials")
			return false
		}
		if subtle.ConstantTimeCompare(
			[]byte(gotSecret), []byte(client.Config().ClientSecret),
		) != 1 {
			_ = oidcError(ctx, fiber.StatusUnauthorized, oidfed.InvalidClient, "invalid client credentials")
			return false
		}
		return true
	case oidcconst.AuthMethodClientSecretPost:
		secret := ctx.FormValue(paramClientSecret)
		if !clientIDMatches(client, formClientID) {
			_ = oidcError(ctx, fiber.StatusUnauthorized, oidfed.InvalidClient, "client_id mismatch")
			return false
		}
		if subtle.ConstantTimeCompare([]byte(secret), []byte(client.Config().ClientSecret)) != 1 {
			_ = oidcError(ctx, fiber.StatusUnauthorized, oidfed.InvalidClient, "invalid client credentials")
			return false
		}
		return true
	default:
		_ = oidcError(ctx, fiber.StatusUnauthorized, oidfed.InvalidClient, "unsupported client authentication method")
		return false
	}
}

func parseBasicAuth(auth string) (id, secret string, ok bool) {
	if !strings.HasPrefix(auth, "Basic ") {
		return "", "", false
	}
	decoded, err := decodeBase64(strings.TrimPrefix(auth, "Basic "))
	if err != nil {
		return "", "", false
	}
	user, pass, found := strings.Cut(decoded, ":")
	if !found {
		return "", "", false
	}
	return user, pass, true
}

// upstreamClientAuthValues builds the upstream client authentication form
// parameters (private_key_jwt) for the given endpoint audience.
func upstreamClientAuthValues(client *entity.ClientEntity, aud string, algs []string) (url.Values, error) {
	assertion, err := client.ClientAssertion(aud, algs...)
	if err != nil {
		return nil, err
	}
	return url.Values{
		paramClientAssertionType: {oidfedconst.OAuthClientAssertionJWTBearer},
		paramClientAssertion:     {string(assertion)},
	}, nil
}

func decodeBase64(s string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		b, err = base64.RawStdEncoding.DecodeString(s)
	}
	return string(b), err
}

// formParams copies all form body parameters of the request.
func formParams(ctx *fiber.Ctx) url.Values {
	values := url.Values{}
	ctx.Request().PostArgs().VisitAll(
		func(key, value []byte) {
			values.Add(string(key), string(value))
		},
	)
	return values
}

// forwardForm POSTs the form to the upstream endpoint and returns the response
// verbatim (status, content-type, body).
func forwardForm(ctx *fiber.Ctx, target string, form url.Values) error {
	resp, err := http.PostForm(target, form)
	if err != nil {
		logger.WithError(err).Error("upstream request failed")
		return fiber.NewError(fiber.StatusBadGateway, "upstream request failed")
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if ct := resp.Header.Get(fiber.HeaderContentType); ct != "" {
		ctx.Set(fiber.HeaderContentType, ct)
	}
	ctx.Status(resp.StatusCode)
	return ctx.Send(body)
}
