package proxy

import (
	oidfed "github.com/go-oidfed/lib"
	"github.com/gofiber/fiber/v2"

	"github.com/go-oidfed/gangway/internal/logger"
)

// handlePAR accepts a pushed authorization request from a downstream RP,
// validates it, signs the request object, and pushes it to the real OP. The
// returned request_uri is passed through.
func (a *App) handlePAR(ctx *fiber.Ctx) error {
	alias := ctx.Params(routeParamOP)
	opm, ok := a.resolveOP(ctx, alias)
	if !ok {
		return nil
	}
	if opm.PushedAuthorizationRequestEndpoint == "" {
		return oidcError(ctx, fiber.StatusBadRequest, oidfed.InvalidRequest, "PAR is not supported by this OP")
	}

	clientID := downstreamClientID(ctx)
	client := a.lookupClient(ctx, clientID)
	if client == nil {
		return nil
	}
	if !authenticateDownstreamClient(ctx, client, ctx.FormValue(paramClientID)) {
		return nil
	}
	if !checkScopes(ctx, client, ctx.FormValue(paramScope)) {
		return nil
	}
	if rt := ctx.FormValue(paramResponseType); rt != responseTypeCode {
		return oidcError(ctx, fiber.StatusBadRequest, errorUnsupportedResponseType, "only 'code' is supported")
	}

	params := formParams(ctx)
	params.Del(paramClientID)
	params.Del(paramClientAssertion)
	params.Del(paramClientAssertionType)
	params.Set(paramClientID, client.EntityID())
	if !upstreamPKCESupported(opm) {
		params.Del(paramCodeChallenge)
		params.Del(paramCodeChallengeMethod)
	}

	requestValues := make(map[string]any, len(params))
	for k, vs := range params {
		requestValues[k] = vs[0]
	}
	requestValues[paramAud] = opm.Issuer
	reqJWT, err := client.RequestObjectProducer().RequestObject(
		requestValues, nil, opm.RequestObjectSigningAlgValuesSupported...,
	)
	if err != nil {
		logger.WithError(err).Error("could not sign request object")
		return fiber.NewError(fiber.StatusInternalServerError, "could not sign request object")
	}
	return a.doPAR(ctx, opm.PushedAuthorizationRequestEndpoint, opm.AuthorizationEndpoint, client, reqJWT)
}
