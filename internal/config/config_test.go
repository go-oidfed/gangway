package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadClients(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "clients.yaml")
	if err := os.WriteFile(path, []byte(`
- id: rp-1
  client_secret: s3cret
  auth_method: client_secret_basic
  scopes: [openid]
  redirect_uris: [https://rp-1.example/cb]
- id: rp-2
  scopes: [openid]
  redirect_uris: [https://rp-2.example/cb]
`), 0o600); err != nil {
		t.Fatal(err)
	}
	clients, err := LoadClients(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(clients) != 2 {
		t.Fatalf("expected 2 clients, got %d", len(clients))
	}
	if len(clients[0].RedirectURIS) != 1 || clients[0].RedirectURIS[0] != "https://rp-1.example/cb" {
		t.Fatalf("redirect_uris not decoded into relying party metadata: %v", clients[0].RedirectURIS)
	}
}

func TestLoadClientsMetadata(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "clients.yaml")
	if err := os.WriteFile(path, []byte(`
- id: rp-1
  client_name: My RP
  client_secret: s3cret
  auth_method: client_secret_basic
  scopes: [openid]
  redirect_uris: [https://rp-1.example/cb]
  client_uri: https://rp-1.example
  subject_type: public
  org: example
`), 0o600); err != nil {
		t.Fatal(err)
	}
	clients, err := LoadClients(path)
	if err != nil {
		t.Fatal(err)
	}
	c := clients[0]
	if c.ClientName != "My RP" {
		t.Fatalf("client_name not decoded, got %q", c.ClientName)
	}
	if c.ClientURI != "https://rp-1.example" {
		t.Fatalf("client_uri not decoded, got %q", c.ClientURI)
	}
	if c.SubjectType != "public" {
		t.Fatalf("subject_type not decoded, got %q", c.SubjectType)
	}
	if got, ok := c.Extra["org"]; !ok || got != "example" {
		t.Fatalf("extra metadata not decoded: %v", c.Extra)
	}
	if c.OpenIDRelyingPartyMetadata.ClientSecret != "" {
		t.Fatalf("gangway client_secret leaked into relying party metadata: %q", c.OpenIDRelyingPartyMetadata.ClientSecret)
	}
	if c.OpenIDRelyingPartyMetadata.TokenEndpointAuthMethod != "" {
		t.Fatalf("gangway auth_method leaked into relying party metadata: %q", c.OpenIDRelyingPartyMetadata.TokenEndpointAuthMethod)
	}
}

func TestLoadClientsRequirePKCE(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "clients.yaml")
	if err := os.WriteFile(path, []byte(`
- id: rp-pub
  auth_method: none
  require_pkce: false
  scopes: [openid]
  redirect_uris: [https://rp-pub.example/cb]
- id: rp-sec
  auth_method: none
  scopes: [openid]
  redirect_uris: [https://rp-sec.example/cb]
`), 0o600); err != nil {
		t.Fatal(err)
	}
	clients, err := LoadClients(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := clients[0].PKCERequired(); got {
		t.Fatalf("rp-pub: require_pkce false should disable the PKCE requirement")
	}
	if !clients[1].PKCERequired() {
		t.Fatalf("rp-sec: require_pkce should default to true")
	}
	if _, leaked := clients[0].Extra["require_pkce"]; leaked {
		t.Fatalf("gangway require_pkce leaked into relying party metadata")
	}
}

func TestLoadClientsDuplicateID(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "clients.yaml")
	if err := os.WriteFile(path, []byte(`
- id: rp-1
  scopes: [openid]
  redirect_uris: [https://rp-1.example/cb]
- id: rp-1
  scopes: [openid]
  redirect_uris: [https://rp-1.example/cb]
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadClients(path); err == nil {
		t.Fatal("expected duplicate client id error")
	}
}

func TestLoadClientsMissingRedirect(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "clients.yaml")
	if err := os.WriteFile(path, []byte(`
- id: rp-1
  scopes: [openid]
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadClients(path); err == nil {
		t.Fatal("expected missing redirect_uris error")
	}
}

func TestMustLoadConfigDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `
server:
  base_url: https://gw.example
federation:
  trust_anchors:
    - entity_id: https://ta.example
signing:
  key_storage: /tmp/gw-keys
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	MustLoadConfig(path)
	cfg := Get()
	if cfg.Server.Addr != ":8080" {
		t.Fatalf("default addr should be :8080, got %s", cfg.Server.Addr)
	}
	if cfg.Federation.EntityID != "https://gw.example" {
		t.Fatalf("entity id should default to base_url, got %s", cfg.Federation.EntityID)
	}
	if cfg.Signing.Federation.RSAKeyLen != 2048 || cfg.Signing.OIDC.RSAKeyLen != 2048 {
		t.Fatalf("rsa_key_len should default to 2048, got %d/%d", cfg.Signing.Federation.RSAKeyLen, cfg.Signing.OIDC.RSAKeyLen)
	}
	if cfg.Logging.Internal.Level != "info" || !cfg.Logging.Internal.StdErr {
		t.Fatalf("logging defaults not applied: %+v", cfg.Logging.Internal)
	}
}

func TestMustLoadConfigMissingTrustAnchors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `
server:
  base_url: https://gw.example
signing:
  key_storage: /tmp/gw-keys
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for missing trust anchors")
		}
	}()
	MustLoadConfig(path)
}
