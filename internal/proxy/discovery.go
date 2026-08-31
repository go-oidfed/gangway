package proxy

import (
	"strings"

	"github.com/go-oidfed/lib/oidfedconst"
	"github.com/gofiber/fiber/v2"

	"github.com/go-oidfed/gangway/internal/logger"
)

// handleOPDiscovery serves the per-OP OIDC discovery document. Endpoints that
// gangway proxies are rewritten to gangway URLs; all other endpoints point
// directly at the upstream OP. The issuer stays the real OP issuer.
func (a *App) handleOPDiscovery(ctx *fiber.Ctx) error {
	alias := ctx.Params(routeParamOP)
	entityID, ok := a.registry.EntityIDFor(alias)
	if !ok {
		return fiber.NewError(fiber.StatusNotFound, "unknown OP")
	}
	opm, err := a.registry.ResolveOP(entityID)
	if err != nil {
		logger.WithError(err).Error("could not resolve OP metadata")
		return fiber.NewError(fiber.StatusNotFound, "OP not resolvable")
	}

	base := strings.TrimSuffix(a.cfg.Server.BaseURL, "/")
	opPath := base + "/ops/" + alias
	doc := *opm
	doc.AuthorizationEndpoint = opPath + "/authorize"
	doc.TokenEndpoint = opPath + "/token"
	if doc.DeviceAuthorizationEndpoint != "" {
		doc.DeviceAuthorizationEndpoint = opPath + "/device_authorization"
	}
	if doc.PushedAuthorizationRequestEndpoint != "" {
		doc.PushedAuthorizationRequestEndpoint = opPath + "/par"
	}
	doc.FederationRegistrationEndpoint = "" // gangway only does automatic registration
	// Gangway always supports PKCE (S256) downstream, so advertise it even if
	// the upstream OP does not. PKCE parameters are only forwarded upstream
	// when the upstream supports them.
	doc.CodeChallengeMethodsSupported = []string{codeChallengeMethodS256}
	if doc.Extra == nil {
		doc.Extra = map[string]any{}
	}
	doc.Extra["proxied_by"] = "gangway"

	ctx.Set(fiber.HeaderContentType, oidfedconst.ContentTypeJSON)
	return ctx.JSON(doc)
}
