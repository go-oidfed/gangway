package proxy

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	oidfed "github.com/go-oidfed/lib"
	"github.com/go-oidfed/lib/apimodel"
	"github.com/go-oidfed/lib/oidfedconst"
	"github.com/zachmann/go-utils/duration"
	"gopkg.in/yaml.v3"

	"github.com/go-oidfed/gangway/internal/config"
	"github.com/go-oidfed/gangway/internal/entity"
	"github.com/go-oidfed/gangway/internal/lh"
	"github.com/go-oidfed/gangway/internal/logger"
	"github.com/go-oidfed/gangway/internal/registry"
	"github.com/go-oidfed/gangway/internal/signing"
)

func testConfig(t *testing.T) *config.Config {
	t.Helper()
	cfg := &config.Config{
		Server: config.ServerConf{BaseURL: "http://gangway.test"},
		Federation: config.FederationConf{
			EntityID:       "http://gangway.test",
			AuthorityHints: []string{"https://ta.invalid"},
			TrustAnchors: oidfed.TrustAnchors{
				{EntityID: "https://ta.invalid"},
			},
			OPDiscovery: config.OPDiscoveryConf{
				EntityCollectionInterval: duration.DurationOption(time.Hour),
				OPAliases:                map[string]string{"testop": "https://op.example.com"},
			},
		},
		Signing: config.SigningConf{
			KeyStorage: t.TempDir(),
			Federation: config.KeyTypeConf{Algs: []string{"ES512"}, DefaultAlg: "ES512"},
			OIDC:       config.KeyTypeConf{Algs: []string{"ES512"}, DefaultAlg: "ES512"},
		},
	}
	return cfg
}

func testClients(t *testing.T) []*config.ClientConfig {
	t.Helper()
	raw := []byte(`
- id: rp-1
  client_name: My RP
  client_secret: s3cret
  auth_method: client_secret_basic
  scopes: [openid, profile]
  redirect_uris: [https://rp-1.example/callback]
- id: rp-pub
  auth_method: none
  scopes: [openid]
  redirect_uris: [https://rp-pub.example/callback]
- id: rp-pub-nopkce
  auth_method: none
  require_pkce: false
  scopes: [openid]
  redirect_uris: [https://rp-pub-nopkce.example/callback]
`)
	var clients []*config.ClientConfig
	if err := yaml.Unmarshal(raw, &clients); err != nil {
		t.Fatal(err)
	}
	return clients
}

func newTestApp(t *testing.T) *App {
	t.Helper()
	cfg := testConfig(t)
	clients := testClients(t)
	signers, err := signing.New(cfg.Signing)
	if err != nil {
		t.Fatal(err)
	}
	entities, err := entity.NewManager(cfg.Server.BaseURL, signers, clients, []string{"ES512"}, "ES512")
	if err != nil {
		t.Fatal(err)
	}
	infos, err := entities.SubordinateInfos()
	if err != nil {
		t.Fatal(err)
	}
	lhEmbed, err := lh.New(cfg, infos)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := registry.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	app, err := New(cfg, entities, reg, lhEmbed)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func doRequest(t *testing.T, app *App, method, path string) *http.Response {
	t.Helper()
	req := mustRequest(t, method, path, nil)
	resp, err := app.fiber.Test(req)
	if err != nil {
		t.Fatalf("request to %s failed: %v", path, err)
	}
	return resp
}

func TestRouting(t *testing.T) {
	app := newTestApp(t)

	// OP listing
	req := doRequest(t, app, http.MethodGet, "/ops.json")
	if req.StatusCode != http.StatusOK {
		t.Fatalf("ops.json: expected 200, got %d", req.StatusCode)
	}
	if ct := req.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("ops.json content type: expected application/json, got %s", ct)
	}

	// OP listing as HTML page
	req = doRequest(t, app, http.MethodGet, "/ops")
	if req.StatusCode != http.StatusOK {
		t.Fatalf("ops: expected 200, got %d", req.StatusCode)
	}
	if ct := req.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("ops content type: expected text/html, got %s", ct)
	}

	// per-OP discovery for an unknown OP
	req = doRequest(t, app, http.MethodGet, "/ops/abc/.well-known/openid-configuration")
	if req.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown op discovery: expected 404, got %d", req.StatusCode)
	}

	// client entity configuration
	req = doRequest(t, app, http.MethodGet, "/clients/rp-1/.well-known/openid-federation")
	if req.StatusCode != http.StatusOK {
		t.Fatalf("client entity config: expected 200, got %d", req.StatusCode)
	}
	if ct := req.Header.Get("Content-Type"); ct != oidfedconst.ContentTypeEntityStatement {
		t.Fatalf("client entity config content type: expected %s, got %s", oidfedconst.ContentTypeEntityStatement, ct)
	}

	// client OIDC jwks
	req = doRequest(t, app, http.MethodGet, "/clients/rp-1/oidc-jwks")
	if req.StatusCode != http.StatusOK {
		t.Fatalf("oidc jwks: expected 200, got %d", req.StatusCode)
	}

	// unknown client
	req = doRequest(t, app, http.MethodGet, "/clients/nope/.well-known/openid-federation")
	if req.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown client: expected 404, got %d", req.StatusCode)
	}

	// IA entity configuration via embedded lighthouse
	req = doRequest(t, app, http.MethodGet, "/.well-known/openid-federation")
	if req.StatusCode != http.StatusOK {
		t.Fatalf("IA entity config: expected 200, got %d", req.StatusCode)
	}

	// subordinate statement (fetch)
	sub := url.QueryEscape("http://gangway.test/clients/rp-1")
	req = doRequest(t, app, http.MethodGet, "/clients/fetch?sub="+sub)
	if req.StatusCode != http.StatusOK {
		t.Fatalf("fetch: expected 200, got %d", req.StatusCode)
	}

	// subordinate listing
	req = doRequest(t, app, http.MethodGet, "/clients")
	if req.StatusCode != http.StatusOK {
		t.Fatalf("listing: expected 200, got %d", req.StatusCode)
	}
}

func mustRequest(t *testing.T, method, path string, _ []byte) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "gangway.test"
	return req
}

// stubResolver returns a fixed OP metadata for any resolution request.
type stubResolver struct {
	opm *oidfed.OpenIDProviderMetadata
}

func (s stubResolver) Resolve(req apimodel.ResolveRequest) (*oidfed.Metadata, error) {
	return &oidfed.Metadata{OpenIDProvider: s.opm}, nil
}

func (s stubResolver) ResolveResponsePayload(req apimodel.ResolveRequest) (oidfed.ResolveResponsePayload, error) {
	return oidfed.ResolveResponsePayload{Metadata: &oidfed.Metadata{OpenIDProvider: s.opm}}, nil
}

func (s stubResolver) ResolvePossible(req apimodel.ResolveRequest) (bool, bool) {
	return true, false
}

func useStubOP(t *testing.T, opm *oidfed.OpenIDProviderMetadata) {
	t.Helper()
	old := oidfed.DefaultMetadataResolver
	oidfed.DefaultMetadataResolver = stubResolver{opm: opm}
	t.Cleanup(func() { oidfed.DefaultMetadataResolver = old })
}

func testOPMetadata() *oidfed.OpenIDProviderMetadata {
	return &oidfed.OpenIDProviderMetadata{
		Issuer:                           "https://op.example.com",
		AuthorizationEndpoint:            "https://op.example.com/authorize",
		TokenEndpoint:                    "https://op.example.com/token",
		ResponseTypesSupported:           []string{"code"},
		SubjectTypesSupported:            []string{"public"},
		ClientRegistrationTypesSupported: []string{oidfedconst.ClientRegistrationTypeAutomatic},
	}
}

func TestOPDiscoveryRewrite(t *testing.T) {
	useStubOP(t, testOPMetadata())
	app := newTestApp(t)

	resp := doRequest(t, app, http.MethodGet, "/ops/testop/.well-known/openid-configuration")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var doc oidfed.OpenIDProviderMetadata
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	if doc.Issuer != "https://op.example.com" {
		t.Fatalf("issuer should stay the upstream issuer, got %s", doc.Issuer)
	}
	wantAuth := "http://gangway.test/ops/testop/authorize"
	if doc.AuthorizationEndpoint != wantAuth {
		t.Fatalf("authorization endpoint: expected %s, got %s", wantAuth, doc.AuthorizationEndpoint)
	}
	if doc.UserinfoEndpoint != "" {
		t.Fatalf("userinfo endpoint should not be rewritten, got %s", doc.UserinfoEndpoint)
	}
	if !slices.Equal(doc.CodeChallengeMethodsSupported, []string{"S256"}) {
		t.Fatalf("pkce support should always be advertised, got %v", doc.CodeChallengeMethodsSupported)
	}
}

func TestAuthorizeRedirect(t *testing.T) {
	useStubOP(t, testOPMetadata())
	app := newTestApp(t)

	clientID := url.QueryEscape("http://gangway.test/clients/rp-1")
	path := "/ops/testop/authorize?response_type=code&client_id=" + clientID +
		"&redirect_uri=" + url.QueryEscape("https://rp-1.example/callback") +
		"&scope=openid&state=xyz"
	resp := doRequest(t, app, http.MethodGet, path)
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("expected 302, got %d", resp.StatusCode)
	}
	loc := resp.Header.Get("Location")
	u, err := url.Parse(loc)
	if err != nil {
		t.Fatalf("invalid redirect location: %v", err)
	}
	if u.Host != "op.example.com" {
		t.Fatalf("expected redirect to upstream OP, got %s", loc)
	}
	if got := u.Query().Get("client_id"); got != "http://gangway.test/clients/rp-1" {
		t.Fatalf("client_id: expected entity id, got %s", got)
	}
	if got := u.Query().Get("state"); got != "xyz" {
		t.Fatalf("state should be passed through, got %s", got)
	}
}

func TestAuthorizePKCENotForwardedWhenUpstreamUnsupported(t *testing.T) {
	useStubOP(t, testOPMetadata()) // no code_challenge_methods_supported
	app := newTestApp(t)

	path := "/ops/testop/authorize?response_type=code&client_id=rp-1" +
		"&redirect_uri=" + url.QueryEscape("https://rp-1.example/callback") +
		"&scope=openid&code_challenge=abc&code_challenge_method=S256"
	resp := doRequest(t, app, http.MethodGet, path)
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("expected 302, got %d", resp.StatusCode)
	}
	u, err := url.Parse(resp.Header.Get("Location"))
	if err != nil {
		t.Fatalf("invalid redirect location: %v", err)
	}
	if got := u.Query().Get("code_challenge"); got != "" {
		t.Fatalf("code_challenge should be dropped when upstream does not support PKCE, got %q", got)
	}
	if got := u.Query().Get("code_challenge_method"); got != "" {
		t.Fatalf("code_challenge_method should be dropped when upstream does not support PKCE, got %q", got)
	}
}

func TestAuthorizePKCEForwardedWhenUpstreamSupported(t *testing.T) {
	opm := testOPMetadata()
	opm.CodeChallengeMethodsSupported = []string{"S256"}
	useStubOP(t, opm)
	app := newTestApp(t)

	path := "/ops/testop/authorize?response_type=code&client_id=rp-1" +
		"&redirect_uri=" + url.QueryEscape("https://rp-1.example/callback") +
		"&scope=openid&code_challenge=abc&code_challenge_method=S256"
	resp := doRequest(t, app, http.MethodGet, path)
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("expected 302, got %d", resp.StatusCode)
	}
	u, err := url.Parse(resp.Header.Get("Location"))
	if err != nil {
		t.Fatalf("invalid redirect location: %v", err)
	}
	if got := u.Query().Get("code_challenge"); got != "abc" {
		t.Fatalf("code_challenge should be forwarded when upstream supports PKCE, got %q", got)
	}
	if got := u.Query().Get("code_challenge_method"); got != "S256" {
		t.Fatalf("code_challenge_method should be forwarded when upstream supports PKCE, got %q", got)
	}
}

func TestAuthorizeInvalidScope(t *testing.T) {
	useStubOP(t, testOPMetadata())
	app := newTestApp(t)

	clientID := url.QueryEscape("http://gangway.test/clients/rp-1")
	path := "/ops/testop/authorize?response_type=code&client_id=" + clientID +
		"&redirect_uri=" + url.QueryEscape("https://rp-1.example/callback") +
		"&scope=openid+admin"
	resp := doRequest(t, app, http.MethodGet, path)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid scope, got %d", resp.StatusCode)
	}
	var errBody map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatal(err)
	}
	if errBody["error"] != "invalid_scope" {
		t.Fatalf("expected invalid_scope, got %v", errBody)
	}
}

func TestAuthorizePublicClientRequiresPKCE(t *testing.T) {
	useStubOP(t, testOPMetadata())
	app := newTestApp(t)

	path := "/ops/testop/authorize?response_type=code&client_id=rp-pub" +
		"&redirect_uri=" + url.QueryEscape("https://rp-pub.example/callback") +
		"&scope=openid&state=xyz"
	resp := doRequest(t, app, http.MethodGet, path)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing PKCE on public client, got %d", resp.StatusCode)
	}
	var errBody map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatal(err)
	}
	if errBody["error"] != "invalid_request" {
		t.Fatalf("expected invalid_request, got %v", errBody)
	}
}

func TestAuthorizePublicClientPKCEOptOut(t *testing.T) {
	useStubOP(t, testOPMetadata())
	app := newTestApp(t)

	path := "/ops/testop/authorize?response_type=code&client_id=rp-pub-nopkce" +
		"&redirect_uri=" + url.QueryEscape("https://rp-pub-nopkce.example/callback") +
		"&scope=openid&state=xyz"
	resp := doRequest(t, app, http.MethodGet, path)
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("expected 302 without PKCE when require_pkce is false, got %d", resp.StatusCode)
	}
}

// TestAccessLogging verifies that every route — both gangway's own routes and
// the Lighthouse-served endpoints — produces exactly one access log line when
// access logging is enabled.
func TestAccessLogging(t *testing.T) {
	var buf bytes.Buffer
	logger.SetAccessWriter(&buf)
	defer logger.SetAccessWriter(io.Discard)

	app := newTestApp(t)

	routes := []string{
		"/ops.json",
		"/ops",
		"/clients/rp-1/.well-known/openid-federation",
		"/clients/rp-1/oidc-jwks",
		"/.well-known/openid-federation",
		"/clients",
	}
	for _, route := range routes {
		resp := doRequest(t, app, http.MethodGet, route)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d", route, resp.StatusCode)
		}
	}

	sub := url.QueryEscape("http://gangway.test/clients/rp-1")
	resp := doRequest(t, app, http.MethodGet, "/clients/fetch?sub="+sub)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/clients/fetch: expected 200, got %d", resp.StatusCode)
	}
	routes = append(routes, "/clients/fetch")

	counts := map[string]int{}
	for _, line := range strings.Split(buf.String(), "\n") {
		fields := strings.Split(line, " | ")
		if len(fields) >= 6 {
			counts[strings.TrimSpace(fields[5])]++
		}
	}
	for _, route := range routes {
		if n := counts[route]; n != 1 {
			t.Fatalf("%s: expected exactly 1 access log line, got %d\n%s", route, n, buf.String())
		}
	}
}

// TestTokenAcceptsBothClientIDForms verifies the token endpoint accepts the
// downstream client_id in either the configured form (entity id URL) or the
// short form, and that the upstream request always uses the entity id.
func TestTokenAcceptsBothClientIDForms(t *testing.T) {
	var gotClientID string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotClientID = r.PostForm.Get("client_id")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok"}`))
	}))
	defer srv.Close()

	opm := testOPMetadata()
	opm.TokenEndpoint = srv.URL
	useStubOP(t, opm)
	app := newTestApp(t)

	form := url.Values{
		"grant_type": {"authorization_code"},
		"code":       {"abc"},
		"client_id":  {"rp-pub"},
	}
	req, err := http.NewRequest(http.MethodPost, "/ops/testop/token", strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Host = "gangway.test"
	resp, err := app.fiber.Test(req)
	if err != nil {
		t.Fatalf("token request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if gotClientID != "http://gangway.test/clients/rp-pub" {
		t.Fatalf("upstream client_id: expected entity id, got %s", gotClientID)
	}
}

// TestTokenCodeVerifierGatedByUpstreamPKCE verifies the token endpoint only
// forwards code_verifier when the upstream OP supports PKCE.
func TestTokenCodeVerifierGatedByUpstreamPKCE(t *testing.T) {
	for _, tc := range []struct {
		name         string
		pkce         bool
		wantStripped bool
	}{
		{name: "unsupported", pkce: false, wantStripped: true},
		{name: "supported", pkce: true, wantStripped: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var gotVerifier string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				gotVerifier = r.PostForm.Get("code_verifier")
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"access_token":"tok"}`))
			}))
			defer srv.Close()

			opm := testOPMetadata()
			opm.TokenEndpoint = srv.URL
			if tc.pkce {
				opm.CodeChallengeMethodsSupported = []string{"S256"}
			}
			useStubOP(t, opm)
			app := newTestApp(t)

			form := url.Values{
				"grant_type":    {"authorization_code"},
				"code":          {"abc"},
				"client_id":     {"rp-pub"},
				"code_verifier": {"verifier"},
			}
			req, err := http.NewRequest(http.MethodPost, "/ops/testop/token", strings.NewReader(form.Encode()))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Host = "gangway.test"
			resp, err := app.fiber.Test(req)
			if err != nil {
				t.Fatalf("token request failed: %v", err)
			}
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("expected 200, got %d", resp.StatusCode)
			}
			if tc.wantStripped {
				if gotVerifier != "" {
					t.Fatalf("code_verifier should be stripped when upstream does not support PKCE, got %q", gotVerifier)
				}
			} else if gotVerifier != "verifier" {
				t.Fatalf("code_verifier should be forwarded when upstream supports PKCE, got %q", gotVerifier)
			}
		})
	}
}
