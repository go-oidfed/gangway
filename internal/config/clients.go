package config

import (
	"encoding/json"
	"os"
	"slices"

	oidfed "github.com/go-oidfed/lib"
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"

	"github.com/go-oidfed/gangway/internal/oidcconst"
)

// gangwayFields lists the ClientConfig keys that are gangway-specific and must
// not be published in the relying party metadata.
var gangwayFields = []string{
	"id",
	"client_secret",
	"auth_method",
	"require_pkce",
	"scopes",
}

// ClientConfig describes a single downstream client. It embeds the OpenID
// Relying Party metadata so all OIDC RP attributes (and arbitrary extra keys)
// can be configured per client and are published in the client's entity
// configuration. Only the fields listed in gangwayFields are gangway-specific;
// everything else is relying party metadata.
type ClientConfig struct {
	ID           string `yaml:"id"`
	ClientSecret string `yaml:"client_secret"`
	// AuthMethod is how the downstream RP authenticates to gangway
	// (none | client_secret_basic | client_secret_post). It is not published
	// in the relying party metadata.
	AuthMethod string `yaml:"auth_method"`
	// RequirePKCE toggles the PKCE (S256) requirement at the authorization
	// endpoint for public clients (auth_method "none"). It defaults to true;
	// set to false to allow public clients to skip PKCE. It is not published
	// in the relying party metadata.
	RequirePKCE *bool    `yaml:"require_pkce"`
	Scopes      []string `yaml:"scopes"`
	oidfed.OpenIDRelyingPartyMetadata
}

// UnmarshalYAML decodes the gangway-specific fields directly and maps all other
// keys onto the embedded relying party metadata. The lib metadata only carries
// JSON tags, so the remaining keys are round-tripped through JSON; unknown keys
// are collected into the metadata's Extra field by the lib.
func (c *ClientConfig) UnmarshalYAML(node *yaml.Node) error {
	type gwFields struct {
		ID           string   `yaml:"id"`
		ClientSecret string   `yaml:"client_secret"`
		AuthMethod   string   `yaml:"auth_method"`
		RequirePKCE  *bool    `yaml:"require_pkce"`
		Scopes       []string `yaml:"scopes"`
	}
	var gw gwFields
	if err := node.Decode(&gw); err != nil {
		return errors.Wrap(err, "could not decode client configuration")
	}
	c.ID = gw.ID
	c.ClientSecret = gw.ClientSecret
	c.AuthMethod = gw.AuthMethod
	c.RequirePKCE = gw.RequirePKCE
	c.Scopes = gw.Scopes

	var all map[string]any
	if err := node.Decode(&all); err != nil {
		return errors.Wrap(err, "could not decode client configuration")
	}
	for _, k := range gangwayFields {
		delete(all, k)
	}
	if len(all) == 0 {
		return nil
	}
	data, err := json.Marshal(all)
	if err != nil {
		return errors.Wrap(err, "could not encode client metadata")
	}
	if err = json.Unmarshal(data, &c.OpenIDRelyingPartyMetadata); err != nil {
		return errors.Wrap(err, "could not decode client metadata")
	}
	return nil
}

// PKCERequired reports whether PKCE must be enforced at the authorization
// endpoint. It defaults to true when require_pkce is not configured.
func (c *ClientConfig) PKCERequired() bool {
	return c.RequirePKCE == nil || *c.RequirePKCE
}

var validDownstreamAuthMethods = []string{
	oidcconst.AuthMethodNone,
	oidcconst.AuthMethodClientSecretBasic,
	oidcconst.AuthMethodClientSecretPost,
}

func (c *ClientConfig) validate() error {
	if c.ID == "" {
		return errors.New("client 'id' must be given")
	}
	if c.AuthMethod == "" {
		c.AuthMethod = oidcconst.AuthMethodNone
	}
	if !slices.Contains(validDownstreamAuthMethods, c.AuthMethod) {
		return errors.Errorf(
			"client '%s': invalid auth_method '%s'",
			c.ID, c.AuthMethod,
		)
	}
	if c.AuthMethod != oidcconst.AuthMethodNone && c.ClientSecret == "" {
		return errors.Errorf(
			"client '%s': client_secret is required for auth_method '%s'",
			c.ID, c.AuthMethod,
		)
	}
	if len(c.RedirectURIS) == 0 {
		return errors.Errorf("client '%s': at least one redirect_uri is required", c.ID)
	}
	if len(c.Scopes) == 0 {
		return errors.Errorf("client '%s': at least one scope is required", c.ID)
	}
	return nil
}

// LoadClients loads the clients from the given file. The file must contain a
// plain YAML list (no wrapper key).
func LoadClients(path string) ([]*ClientConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.Wrapf(err, "could not read clients file '%s'", path)
	}
	var clients []*ClientConfig
	if err = yaml.Unmarshal(data, &clients); err != nil {
		return nil, errors.Wrap(err, "could not parse clients file")
	}
	seen := map[string]bool{}
	for i, c := range clients {
		if err = c.validate(); err != nil {
			return nil, errors.Wrapf(err, "invalid client at index %d", i)
		}
		if seen[c.ID] {
			return nil, errors.Errorf("duplicate client id '%s'", c.ID)
		}
		seen[c.ID] = true
	}
	return clients, nil
}
