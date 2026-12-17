package proxy

import (
	"fmt"
	"io"
	"slices"
	"strings"

	oidfed "github.com/go-oidfed/lib"
	"github.com/go-oidfed/lib/oidfedconst"
	"github.com/gofiber/fiber/v2"
)

// OPInfo is the JSON representation of a supported OP.
type OPInfo struct {
	EntityID     string   `json:"entity_id"`
	Issuer       string   `json:"issuer"`
	DisplayName  string   `json:"display_name,omitempty"`
	Description  string   `json:"description,omitempty"`
	Keywords     []string `json:"keywords,omitempty"`
	LogoURI      string   `json:"logo_uri,omitempty"`
	DiscoveryURL string   `json:"discovery_url"`
}

func (a *App) opInfos() []OPInfo {
	base := strings.TrimSuffix(a.cfg.Server.BaseURL, "/")
	out := make([]OPInfo, 0)
	for _, e := range a.registry.ListOPs() {
		alias := a.registry.AliasFor(e.EntityID)
		info := OPInfo{
			EntityID:     e.EntityID,
			Issuer:       e.EntityID,
			DisplayName:  displayName(e),
			Description:  description(e),
			Keywords:     keywords(e),
			LogoURI:      logoURI(e),
			DiscoveryURL: base + "/ops/" + alias + "/.well-known/openid-configuration",
		}
		out = append(out, info)
	}
	slices.SortFunc(out, func(a, b OPInfo) int { return strings.Compare(a.EntityID, b.EntityID) })
	return out
}

// handleOpsListJSON returns the list of supported OPs as JSON.
func (a *App) handleOpsListJSON(ctx *fiber.Ctx) error {
	return ctx.JSON(a.opInfos())
}

const opsListHTML = `<!DOCTYPE html>
<html>
<head>
<title>Gangway - supported OPs</title>
<style>
body { font-family: sans-serif; margin: 2em; }
table { border-collapse: collapse; }
td, th { border: 1px solid #ccc; padding: 0.5em 1em; text-align: left; }
</style>
</head>
<body>
<h1>Supported OPs</h1>
<table>
<tr><th>OP</th><th>Discovery URL</th></tr>
%s
</table>
</body>
</html>`

// handleOpsListHTML returns a simple HTML page listing the supported OPs.
func (a *App) handleOpsListHTML(ctx *fiber.Ctx) error {
	var rows strings.Builder
	for _, info := range a.opInfos() {
		name := info.DisplayName
		if name == "" {
			name = info.EntityID
		}
		_, _ = fmt.Fprintf(
			&rows,
			`<tr><td>%s</td><td><a href="%s">%s</a></td></tr>`,
			htmlEscape(name), htmlEscape(info.DiscoveryURL), htmlEscape(info.DiscoveryURL),
		)
	}
	ctx.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	_, err := io.WriteString(ctx, fmt.Sprintf(opsListHTML, rows.String()))
	return err
}

func htmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;")
	return r.Replace(s)
}

func entityInfoFor(e *oidfed.CollectedEntity, entityType string) *oidfed.EntityTypeInfo {
	if e == nil || e.EntityInfos == nil {
		return nil
	}
	info, ok := e.EntityInfos[entityType]
	if !ok {
		return nil
	}
	return &info
}

func displayName(e *oidfed.CollectedEntity) string {
	if info := entityInfoFor(e, oidfedconst.EntityTypeOpenIDProvider); info != nil && info.DisplayName != "" {
		return info.DisplayName
	}
	if info := entityInfoFor(e, oidfedconst.EntityTypeFederationEntity); info != nil && info.DisplayName != "" {
		return info.DisplayName
	}
	return ""
}

func description(e *oidfed.CollectedEntity) string {
	if info := entityInfoFor(e, oidfedconst.EntityTypeOpenIDProvider); info != nil {
		return info.Description
	}
	return ""
}

func keywords(e *oidfed.CollectedEntity) []string {
	if info := entityInfoFor(e, oidfedconst.EntityTypeOpenIDProvider); info != nil {
		return info.Keywords
	}
	return nil
}

func logoURI(e *oidfed.CollectedEntity) string {
	if info := entityInfoFor(e, oidfedconst.EntityTypeOpenIDProvider); info != nil {
		return info.LogoURI
	}
	return ""
}
