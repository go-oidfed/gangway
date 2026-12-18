package entity

import (
	"strings"
	"time"

	oidfed "github.com/go-oidfed/lib"
	"github.com/go-oidfed/lib/jwx"
	"github.com/go-oidfed/lib/oidfedconst"
	"github.com/go-oidfed/lib/unixtime"
	"github.com/go-oidfed/lighthouse/storage/model"
	"github.com/pkg/errors"

	"github.com/go-oidfed/gangway/internal/config"
	"github.com/go-oidfed/gangway/internal/oidcconst"
	"github.com/go-oidfed/gangway/internal/signing"
)

// DefaultEntityConfigurationLifetime is the lifetime of client entity
// configurations and subordinate statements.
const DefaultEntityConfigurationLifetime = 24 * time.Hour

// OAuth/OIDC values advertised in client metadata.
const (
	responseTypeCode           = "code"
	grantTypeAuthorizationCode = "authorization_code"
	grantTypeRefreshToken      = "refresh_token"
	grantTypeDeviceCode        = "urn:ietf:params:oauth:grant-type:device_code"
)

// ClientEntity represents one downstream client as a federation leaf entity
// managed by gangway.
type ClientEntity struct {
	cfg            *config.ClientConfig
	baseURL        string
	entityID       string
	signers        *signing.ClientSigners
	oidcAlgs       []string
	oidcDefaultAlg string
	roProducer     *oidfed.RequestObjectProducer
}

// NewClientEntity creates a client entity. The entity id is derived from the
// base URL and the client id.
func NewClientEntity(
	cfg *config.ClientConfig,
	baseURL string,
	signers *signing.Signers,
	oidcAlgs []string,
	oidcDefaultAlg string,
) (*ClientEntity, error) {
	cs, err := signers.Client(cfg.ID, cfg.ID)
	if err != nil {
		return nil, err
	}
	baseURL = strings.TrimSuffix(baseURL, "/")
	entityID := baseURL + oidcconst.ClientsPath + "/" + cfg.ID
	return &ClientEntity{
		cfg:            cfg,
		baseURL:        baseURL,
		entityID:       entityID,
		signers:        cs,
		oidcAlgs:       oidcAlgs,
		oidcDefaultAlg: oidcDefaultAlg,
		roProducer:     oidfed.NewRequestObjectProducer(entityID, cs.OIDC, time.Minute),
	}, nil
}

// Config returns the client configuration.
func (c *ClientEntity) Config() *config.ClientConfig {
	return c.cfg
}

// EntityID returns the entity id of this client.
func (c *ClientEntity) EntityID() string {
	return c.entityID
}

// RPMetadata returns the OpenID Relying Party metadata of this client. The
// configured metadata is used as the base. Fields that gangway can reasonably
// default (response types, grant types, application type) are only filled in
// when not configured; gangway-computed fields (scope, authentication, key
// material, registration type) always override any configured value.
func (c *ClientEntity) RPMetadata() *oidfed.OpenIDRelyingPartyMetadata {
	m := c.cfg.OpenIDRelyingPartyMetadata
	m.Scope = strings.Join(c.cfg.Scopes, " ")
	if len(m.ResponseTypes) == 0 {
		m.ResponseTypes = []string{responseTypeCode}
	}
	if len(m.GrantTypes) == 0 {
		m.GrantTypes = []string{
			grantTypeAuthorizationCode,
			grantTypeRefreshToken,
			grantTypeDeviceCode,
		}
	}
	if m.ApplicationType == "" {
		m.ApplicationType = "web"
	}
	m.TokenEndpointAuthMethod = oidfedconst.AuthMethodPrivateKeyJWT
	m.TokenEndpointAuthSigningAlg = c.oidcDefaultAlg
	m.TokenEndpointAuthSigningAlgValuesSupported = c.oidcAlgs
	m.RequestObjectSigningAlgValuesSupported = c.oidcAlgs
	m.JWKSURI = c.baseURL + oidcconst.ClientsPath + "/" + c.cfg.ID + oidcconst.OIDCJWKSSuffix
	m.ClientRegistrationTypes = []string{oidfedconst.ClientRegistrationTypeAutomatic}
	return &m
}

// EntityConfigurationPayload returns the payload for the client's self-issued
// entity configuration.
func (c *ClientEntity) EntityConfigurationPayload() (*oidfed.EntityStatementPayload, error) {
	jwks, err := c.signers.Federation.JWKS()
	if err != nil {
		return nil, errors.Wrap(err, "could not get federation jwks")
	}
	now := time.Now()
	return &oidfed.EntityStatementPayload{
		Issuer:         c.entityID,
		Subject:        c.entityID,
		IssuedAt:       unixtime.Unixtime{Time: now},
		ExpiresAt:      unixtime.Unixtime{Time: now.Add(DefaultEntityConfigurationLifetime)},
		JWKS:           jwks,
		AuthorityHints: []string{c.baseURL},
		Metadata: &oidfed.Metadata{
			RelyingParty: c.RPMetadata(),
		},
	}, nil
}

// EntityConfigurationJWT returns the signed entity configuration of this client.
func (c *ClientEntity) EntityConfigurationJWT() ([]byte, error) {
	payload, err := c.EntityConfigurationPayload()
	if err != nil {
		return nil, err
	}
	signer := jwx.NewEntityStatementSigner(c.signers.Federation)
	return signer.JWT(*payload)
}

// SubordinateInfo returns the subordinate entry used to seed the embedded
// Lighthouse subordinate store.
func (c *ClientEntity) SubordinateInfo() (model.ExtendedSubordinateInfo, error) {
	payload, err := c.EntityConfigurationPayload()
	if err != nil {
		return model.ExtendedSubordinateInfo{}, err
	}
	return model.ExtendedSubordinateInfo{
		BasicSubordinateInfo: model.BasicSubordinateInfo{
			EntityID: c.EntityID(),
			SubordinateEntityTypes: []model.SubordinateEntityType{
				{EntityType: oidfedconst.EntityTypeOpenIDRelyingParty},
			},
			Status: model.StatusActive,
		},
		JWKS: model.NewJWKS(payload.JWKS),
	}, nil
}

// OIDCJWKS returns the current OIDC public keys of this client.
func (c *ClientEntity) OIDCJWKS() (jwx.JWKS, error) {
	return c.signers.OIDC.JWKS()
}

// RequestObjectProducer returns the producer for request objects and client
// assertions of this client.
func (c *ClientEntity) RequestObjectProducer() *oidfed.RequestObjectProducer {
	return c.roProducer
}

// ClientAssertion creates a client assertion for the given audience, using one
// of the passed algorithms if possible.
func (c *ClientEntity) ClientAssertion(aud string, algs ...string) ([]byte, error) {
	return c.roProducer.ClientAssertion(aud, algs...)
}
