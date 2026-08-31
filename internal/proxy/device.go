package proxy

import (
	oidfed "github.com/go-oidfed/lib"
	"github.com/gofiber/fiber/v2"
)

// handleDeviceAuthorization authenticates the downstream client, applies the
// scope gate, and forwards the device authorization request to the real OP with
// translated client authentication.
func (a *App) handleDeviceAuthorization(ctx *fiber.Ctx) error {
	alias := ctx.Params(routeParamOP)
	opm, ok := a.resolveOP(ctx, alias)
	if !ok {
		return nil
	}
	if opm.DeviceAuthorizationEndpoint == "" {
		return oidcError(ctx, fiber.StatusBadRequest, oidfed.InvalidRequest, "device authorization is not supported by this OP")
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

	form := formParams(ctx)
	form.Del(paramClientID)
	form.Del(paramClientAssertion)
	form.Del(paramClientAssertionType)
	form.Set(paramClientID, client.EntityID())
	authVals, err := upstreamClientAuthValues(
		client, opm.DeviceAuthorizationEndpoint, opm.TokenEndpointAuthSigningAlgValuesSupported,
	)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "could not create client assertion")
	}
	for k, vs := range authVals {
		form[k] = vs
	}
	return forwardForm(ctx, opm.DeviceAuthorizationEndpoint, form)
}
