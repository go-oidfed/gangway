package entity

import (
	"slices"
	"testing"

	oidfed "github.com/go-oidfed/lib"

	"github.com/go-oidfed/gangway/internal/config"
	"github.com/go-oidfed/gangway/internal/signing"
)

func testClientCfg() *config.ClientConfig {
	return &config.ClientConfig{
		ID:           "rp-1",
		ClientSecret: "s3cret",
		AuthMethod:   "client_secret_basic",
		Scopes:       []string{"openid", "profile"},
		OpenIDRelyingPartyMetadata: oidfed.OpenIDRelyingPartyMetadata{
			ClientName:   "My RP",
			RedirectURIS: []string{"https://rp-1.example/callback"},
			ClientURI:    "https://rp-1.example",
			SubjectType:  "public",
			Extra:        map[string]any{"org": "example"},
		},
	}
}

func TestClientEntity(t *testing.T) {
	cfg := config.SigningConf{
		KeyStorage: t.TempDir(),
		Federation: config.KeyTypeConf{Algs: []string{"ES512"}, DefaultAlg: "ES512"},
		OIDC:       config.KeyTypeConf{Algs: []string{"ES512", "RS256"}, DefaultAlg: "ES512"},
	}
	signers, err := signing.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClientEntity(testClientCfg(), "http://gw.example", signers, []string{"ES512", "RS256"}, "ES512")
	if err != nil {
		t.Fatal(err)
	}
	if client.EntityID() != "http://gw.example/clients/rp-1" {
		t.Fatalf("unexpected entity id: %s", client.EntityID())
	}

	jwt, err := client.EntityConfigurationJWT()
	if err != nil {
		t.Fatal(err)
	}
	es, err := oidfed.ParseEntityStatement(jwt)
	if err != nil {
		t.Fatalf("entity configuration did not parse: %v", err)
	}
	if es.Subject != client.EntityID() {
		t.Fatalf("entity configuration subject mismatch: %s", es.Subject)
	}
	if es.Metadata == nil || es.Metadata.RelyingParty == nil {
		t.Fatal("entity configuration missing relying party metadata")
	}
	if es.Metadata.RelyingParty.JWKSURI != "http://gw.example/clients/rp-1/oidc-jwks" {
		t.Fatalf("unexpected jwks_uri: %s", es.Metadata.RelyingParty.JWKSURI)
	}
	if es.Metadata.RelyingParty.ClientName != "My RP" {
		t.Fatalf("client_name not published: %q", es.Metadata.RelyingParty.ClientName)
	}
	if es.Metadata.RelyingParty.ClientURI != "https://rp-1.example" {
		t.Fatalf("client_uri not published: %q", es.Metadata.RelyingParty.ClientURI)
	}
	if got, ok := es.Metadata.RelyingParty.Extra["org"]; !ok || got != "example" {
		t.Fatalf("extra metadata not published: %v", es.Metadata.RelyingParty.Extra)
	}
	if es.Metadata.RelyingParty.TokenEndpointAuthMethod != "private_key_jwt" {
		t.Fatalf("token_endpoint_auth_method should be forced to private_key_jwt, got %q", es.Metadata.RelyingParty.TokenEndpointAuthMethod)
	}

	info, err := client.SubordinateInfo()
	if err != nil {
		t.Fatalf("could not build subordinate info: %v", err)
	}
	if info.Metadata != nil {
		t.Fatalf("subordinate statement must not include metadata")
	}
	if info.EntityID != client.EntityID() {
		t.Fatalf("subordinate entity id mismatch: %s", info.EntityID)
	}

	_, err = client.OIDCJWKS()
	if err != nil {
		t.Fatalf("could not get OIDC jwks: %v", err)
	}
	assertion, err := client.ClientAssertion("https://op.example.com/token")
	if err != nil {
		t.Fatalf("could not create client assertion: %v", err)
	}
	if len(assertion) == 0 {
		t.Fatal("empty client assertion")
	}
}

func TestClientEntityDefaultableMetadata(t *testing.T) {
	signers, err := signing.New(config.SigningConf{
		KeyStorage: t.TempDir(),
		Federation: config.KeyTypeConf{Algs: []string{"ES512"}, DefaultAlg: "ES512"},
		OIDC:       config.KeyTypeConf{Algs: []string{"ES512"}, DefaultAlg: "ES512"},
	})
	if err != nil {
		t.Fatal(err)
	}

	client, err := NewClientEntity(testClientCfg(), "http://gw.example", signers, []string{"ES512"}, "ES512")
	if err != nil {
		t.Fatal(err)
	}
	rp := client.RPMetadata()
	if !slices.Equal(rp.ResponseTypes, []string{responseTypeCode}) {
		t.Fatalf("default response_types not applied: %v", rp.ResponseTypes)
	}
	if !slices.Equal(rp.GrantTypes, []string{grantTypeAuthorizationCode, grantTypeRefreshToken, grantTypeDeviceCode}) {
		t.Fatalf("default grant_types not applied: %v", rp.GrantTypes)
	}
	if rp.ApplicationType != "web" {
		t.Fatalf("default application_type not applied: %q", rp.ApplicationType)
	}

	cfg := testClientCfg()
	cfg.OpenIDRelyingPartyMetadata.ResponseTypes = []string{"code", "token"}
	cfg.OpenIDRelyingPartyMetadata.GrantTypes = []string{"authorization_code"}
	cfg.OpenIDRelyingPartyMetadata.ApplicationType = "native"
	client, err = NewClientEntity(cfg, "http://gw.example", signers, []string{"ES512"}, "ES512")
	if err != nil {
		t.Fatal(err)
	}
	rp = client.RPMetadata()
	if !slices.Equal(rp.ResponseTypes, []string{"code", "token"}) {
		t.Fatalf("configured response_types not preserved: %v", rp.ResponseTypes)
	}
	if !slices.Equal(rp.GrantTypes, []string{"authorization_code"}) {
		t.Fatalf("configured grant_types not preserved: %v", rp.GrantTypes)
	}
	if rp.ApplicationType != "native" {
		t.Fatalf("configured application_type not preserved: %q", rp.ApplicationType)
	}
}
