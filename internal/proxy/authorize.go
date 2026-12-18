package proxy

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"

	oidfed "github.com/go-oidfed/lib"
	"github.com/go-oidfed/lib/oidfedconst"
	"github.com/gofiber/fiber/v3"

	"github.com/go-oidfed/gangway/internal/entity"
	"github.com/go-oidfed/gangway/internal/logger"
)

// upstreamPKCESupported reports whether the upstream OP supports PKCE (S256).
// Gangway always supports PKCE downstream, but PKCE parameters are only
// forwarded to the upstream OP when it advertises support.
func upstreamPKCESupported(opm *oidfed.OpenIDProviderMetadata) bool {
	return slices.Contains(opm.CodeChallengeMethodsSupported, codeChallengeMethodS256)
}

// handleAuthorize validates a downstream authorization request, signs a
// request object for the client entity, and redirects the browser to the real
// OP (using PAR when the OP requires or supports it).
func (a *App) handleAuthorize(ctx fiber.Ctx) error {
	alias := ctx.Params(routeParamOP)
	opm, ok := a.resolveOP(ctx, alias)
	if !ok {
		return nil
	}

	clientID := authParam(ctx, paramClientID)
	redirectURI := authParam(ctx, paramRedirectURI)
	scope := authParam(ctx, paramScope)

	client := a.lookupClient(ctx, clientID)
	if client == nil {
		return nil
	}
	if rt := authParam(ctx, paramResponseType); rt != responseTypeCode {
		return oidcError(ctx, fiber.StatusBadRequest, errorUnsupportedResponseType, "only 'code' is supported")
	}
	if !checkRedirectURI(ctx, client, redirectURI) {
		return nil
	}
	if !checkScopes(ctx, client, scope) {
		return nil
	}
	if isPublicClient(client) && client.Config().PKCERequired() {
		challenge := authParam(ctx, paramCodeChallenge)
		if challenge == "" || authParam(ctx, paramCodeChallengeMethod) != codeChallengeMethodS256 {
			return oidcError(ctx, fiber.StatusBadRequest, oidfed.InvalidRequest, "PKCE (S256) is required for public clients")
		}
	}

	// Pass through an already-issued request_uri (e.g. from the PAR endpoint).
	if requestURI := authParam(ctx, paramRequestURI); requestURI != "" {
		return ctx.Redirect().Status(fiber.StatusFound).To(authRedirect(opm.AuthorizationEndpoint, url.Values{
			paramClientID:   {client.EntityID()},
			paramRequestURI: {requestURI},
		}))
	}

	params := url.Values{}
	params.Set(paramResponseType, responseTypeCode)
	params.Set(paramClientID, client.EntityID())
	params.Set(paramRedirectURI, redirectURI)
	params.Set(paramScope, scope)
	for _, k := range []string{
		paramState, paramNonce, paramPrompt, paramUILocales, paramLoginHint, paramMaxAge, paramACRValues, paramClaims, paramDisplay,
	} {
		if v := authParam(ctx, k); v != "" {
			params.Set(k, v)
		}
	}
	if upstreamPKCESupported(opm) {
		for _, k := range []string{paramCodeChallenge, paramCodeChallengeMethod} {
			if v := authParam(ctx, k); v != "" {
				params.Set(k, v)
			}
		}
	}

	usePAR := opm.PushedAuthorizationRequestEndpoint != "" && opm.RequirePushedAuthorizationRequests
	useJAR := opm.RequestParameterSupported || opm.RequireSignedRequestObject || usePAR
	if !useJAR {
		return ctx.Redirect().Status(fiber.StatusFound).To(authRedirect(opm.AuthorizationEndpoint, params))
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

	if usePAR {
		return a.doPAR(ctx, opm.PushedAuthorizationRequestEndpoint, opm.AuthorizationEndpoint, client, reqJWT)
	}

	return ctx.Redirect().Status(fiber.StatusFound).To(authRedirect(opm.AuthorizationEndpoint, url.Values{
		paramClientID: {client.EntityID()},
		paramRequest:  {string(reqJWT)},
	}))
}

// doPAR pushes the signed request object to the real OP and redirects the
// browser to the authorization endpoint with the returned request_uri.
func (a *App) doPAR(
	ctx fiber.Ctx,
	parEndpoint, authEndpoint string,
	client *entity.ClientEntity,
	reqJWT []byte,
) error {
	form := url.Values{}
	form.Set(paramClientID, client.EntityID())
	form.Set(paramRequest, string(reqJWT))
	authVals, err := upstreamClientAuthValues(client, parEndpoint, nil)
	if err != nil {
		logger.WithError(err).Error("could not create client assertion for PAR")
		return fiber.NewError(fiber.StatusInternalServerError, "could not create client assertion")
	}
	for k, vs := range authVals {
		form[k] = vs
	}
	resp, err := http.PostForm(parEndpoint, form)
	if err != nil {
		logger.WithError(err).Error("PAR request failed")
		return fiber.NewError(fiber.StatusBadGateway, "PAR request failed")
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		ctx.Status(resp.StatusCode)
		ctx.Set(fiber.HeaderContentType, oidfedconst.ContentTypeJSON)
		return ctx.Send(body)
	}
	var parRes struct {
		RequestURI string `json:"request_uri"`
	}
	if err = json.Unmarshal(body, &parRes); err != nil || parRes.RequestURI == "" {
		logger.WithError(err).Error("invalid PAR response")
		return fiber.NewError(fiber.StatusBadGateway, "invalid PAR response")
	}
	return ctx.Redirect().Status(fiber.StatusFound).To(authRedirect(authEndpoint, url.Values{
		paramClientID:   {client.EntityID()},
		paramRequestURI: {parRes.RequestURI},
	}))
}

// authRedirect builds an authorization endpoint URL from query parameters.
func authRedirect(authEndpoint string, params url.Values) string {
	return authEndpoint + "?" + params.Encode()
}
