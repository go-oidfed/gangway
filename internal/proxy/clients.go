package proxy

import (
	"github.com/go-oidfed/lib/oidfedconst"
	"github.com/gofiber/fiber/v2"

	"github.com/go-oidfed/gangway/internal/logger"
)

// handleClientEntityConfiguration serves the self-issued entity configuration
// of a client.
func (a *App) handleClientEntityConfiguration(ctx *fiber.Ctx) error {
	client := a.entities.Lookup(ctx.Params(routeParamCID))
	if client == nil {
		return fiber.NewError(fiber.StatusNotFound, "unknown client")
	}
	jwt, err := client.EntityConfigurationJWT()
	if err != nil {
		logger.WithError(err).Error("could not sign client entity configuration")
		return fiber.NewError(fiber.StatusInternalServerError, "could not sign entity configuration")
	}
	ctx.Set(fiber.HeaderContentType, oidfedconst.ContentTypeEntityStatement)
	return ctx.Send(jwt)
}

// handleClientOIDCJWKS serves the current OIDC public keys of a client.
func (a *App) handleClientOIDCJWKS(ctx *fiber.Ctx) error {
	client := a.entities.Lookup(ctx.Params(routeParamCID))
	if client == nil {
		return fiber.NewError(fiber.StatusNotFound, "unknown client")
	}
	jwks, err := client.OIDCJWKS()
	if err != nil {
		logger.WithError(err).Error("could not get client oidc jwks")
		return fiber.NewError(fiber.StatusInternalServerError, "could not get jwks")
	}
	ctx.Set(fiber.HeaderContentType, oidfedconst.ContentTypeJWKSetJSON)
	return ctx.JSON(jwks)
}
