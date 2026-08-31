package proxy

import (
	oidfed "github.com/go-oidfed/lib"
	"github.com/gofiber/fiber/v2"
)

// handleToken authenticates the downstream client, translates the token
// request (client_id + client authentication), forwards it to the real OP, and
// returns the token response verbatim. It handles the authorization_code,
// refresh_token, and device_code grants.
func (a *App) handleToken(ctx *fiber.Ctx) error {
	alias := ctx.Params(routeParamOP)
	opm, ok := a.resolveOP(ctx, alias)
	if !ok {
		return nil
	}
	if ctx.FormValue(paramGrantType) == "" {
		return oidcError(ctx, fiber.StatusBadRequest, oidfed.InvalidRequest, "missing grant_type")
	}

	clientID := downstreamClientID(ctx)
	client := a.lookupClient(ctx, clientID)
	if client == nil {
		return nil
	}
	if !authenticateDownstreamClient(ctx, client, ctx.FormValue(paramClientID)) {
		return nil
	}
	if scope := ctx.FormValue(paramScope); scope != "" {
		if !checkScopes(ctx, client, scope) {
			return nil
		}
	}

	form := formParams(ctx)
	form.Del(paramClientID)
	form.Del(paramClientAssertion)
	form.Del(paramClientAssertionType)
	form.Set(paramClientID, client.EntityID())
	if !upstreamPKCESupported(opm) {
		form.Del(paramCodeVerifier)
	}
	authVals, err := upstreamClientAuthValues(
		client, opm.TokenEndpoint, opm.TokenEndpointAuthSigningAlgValuesSupported,
	)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "could not create client assertion")
	}
	for k, vs := range authVals {
		form[k] = vs
	}
	return forwardForm(ctx, opm.TokenEndpoint, form)
}
