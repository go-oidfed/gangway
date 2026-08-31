package registry

import (
	"encoding/base64"

	oidfed "github.com/go-oidfed/lib"
	"github.com/go-oidfed/lib/apimodel"
	"github.com/go-oidfed/lib/oidfedconst"
	"github.com/pkg/errors"

	"github.com/go-oidfed/gangway/internal/config"
)

// Registry discovers and resolves the OPs offered by gangway.
type Registry struct {
	trustAnchorIDs []string
	cfg            config.OPDiscoveryConf
	collector      oidfed.EntityCollector
	periodic       *oidfed.PeriodicEntityCollector
	aliases        map[string]string // alias -> entity id
	byEntity       map[string]string // entity id -> alias
}

// New creates the OP registry and starts periodic collection.
func New(cfg *config.Config) (*Registry, error) {
	trustAnchorIDs := cfg.Federation.TrustAnchors.EntityIDs()
	var base oidfed.EntityCollector = &oidfed.SimpleEntityCollector{}
	if cfg.Federation.OPDiscovery.UseEntityCollectionEndpoint {
		base = oidfed.SmartRemoteEntityCollector{TrustAnchors: trustAnchorIDs}
	}
	filters := []oidfed.EntityCollectionFilter{
		oidfed.EntityCollectionFilterOPs(),
	}
	if len(cfg.Federation.OPDiscovery.RequiredOPTrustMarks) > 0 {
		filters = append(
			filters, oidfed.NewEntityCollectionFilter(
				func(e *oidfed.CollectedEntity) bool {
					for _, t := range cfg.Federation.OPDiscovery.RequiredOPTrustMarks {
						if e.TrustMarks.FindByType(t) == nil {
							return false
						}
					}
					return true
				},
			),
		)
	}
	collector := oidfed.FilterableVerifiedChainsEntityCollector{
		Collector: base,
		Filters:   filters,
	}
	r := &Registry{
		trustAnchorIDs: trustAnchorIDs,
		cfg:            cfg.Federation.OPDiscovery,
		collector:      collector,
		aliases:        map[string]string{},
		byEntity:       map[string]string{},
	}
	for alias, entityID := range cfg.Federation.OPDiscovery.OPAliases {
		r.aliases[alias] = entityID
		r.byEntity[entityID] = alias
	}
	r.periodic = &oidfed.PeriodicEntityCollector{
		Collector:    collector,
		TrustAnchors: trustAnchorIDs,
		Interval:     cfg.Federation.OPDiscovery.EntityCollectionInterval.Duration(),
		Concurrency:  8,
	}
	r.periodic.Start()
	return r, nil
}

// ListOPs returns the currently discovered OPs (deduplicated, filtered). It
// serves from the periodic collector's cached collection; while the cache is
// cold (before the first background refresh completes) it falls back to a
// synchronous live collection so the response is still correct.
func (r *Registry) ListOPs() []*oidfed.CollectedEntity {
	seen := map[string]*oidfed.CollectedEntity{}
	for _, ta := range r.trustAnchorIDs {
		req := apimodel.EntityCollectionRequest{
			TrustAnchor: ta,
			EntityTypes: []string{oidfedconst.EntityTypeOpenIDProvider},
		}
		res, errRes := r.periodic.CollectEntities(req)
		if errRes != nil {
			res, errRes = r.collector.CollectEntities(req)
		}
		if errRes != nil {
			continue
		}
		for _, e := range res.Entities {
			if r.isExcluded(e.EntityID) {
				continue
			}
			if _, ok := seen[e.EntityID]; !ok {
				seen[e.EntityID] = e
			}
		}
	}
	out := make([]*oidfed.CollectedEntity, 0, len(seen))
	for _, e := range seen {
		out = append(out, e)
	}
	return out
}

func (r *Registry) isExcluded(entityID string) bool {
	for _, e := range r.cfg.ExcludedOPs {
		if e == entityID {
			return true
		}
	}
	return false
}

// ResolveOP resolves the OpenIDProviderMetadata for the given issuer, using
// the lib's default metadata resolver (cached).
func (r *Registry) ResolveOP(issuer string) (*oidfed.OpenIDProviderMetadata, error) {
	metadata, err := oidfed.DefaultMetadataResolver.Resolve(
		apimodel.ResolveRequest{
			Subject:     issuer,
			TrustAnchor: r.trustAnchorIDs,
			EntityTypes: []string{oidfedconst.EntityTypeOpenIDProvider},
		},
	)
	if err != nil {
		return nil, errors.Wrapf(err, "could not resolve OP metadata for %s", issuer)
	}
	if metadata == nil || metadata.OpenIDProvider == nil {
		return nil, errors.Errorf("no openid_provider metadata for %s", issuer)
	}
	return metadata.OpenIDProvider, nil
}

// EntityIDFor returns the OP entity id for the given route alias.
func (r *Registry) EntityIDFor(alias string) (string, bool) {
	entityID, ok := r.aliases[alias]
	if ok {
		return entityID, true
	}
	decoded, err := base64.RawURLEncoding.DecodeString(alias)
	if err != nil || decoded == nil {
		return "", false
	}
	return string(decoded), true
}

// AliasFor returns the route alias for the given OP entity id.
func (r *Registry) AliasFor(entityID string) string {
	if alias, ok := r.byEntity[entityID]; ok {
		return alias
	}
	return base64.RawURLEncoding.EncodeToString([]byte(entityID))
}
