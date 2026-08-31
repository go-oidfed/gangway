package lh

import (
	"encoding/base64"
	"io"
	"net/http"

	"github.com/go-oidfed/lib/cache"
	"github.com/go-oidfed/lighthouse"
	apistats "github.com/go-oidfed/lighthouse/api/stats"
	"github.com/go-oidfed/lighthouse/storage"
	"github.com/go-oidfed/lighthouse/storage/model"
	"github.com/pkg/errors"

	"github.com/go-oidfed/gangway/internal/config"
	"github.com/go-oidfed/gangway/internal/lhstorage"
	"github.com/go-oidfed/gangway/internal/oidcconst"
)

// subordinateStatementCacheKey mirrors lighthouse/internal.SubordinateStatementCacheKey.
const subordinateStatementCacheKeyPrefix = "lh:subordinate_statement"

func subordinateStatementCacheKey(entityID string) string {
	return cache.Key(
		subordinateStatementCacheKeyPrefix,
		base64.URLEncoding.EncodeToString([]byte(entityID)),
	)
}

// Embed wraps the embedded Lighthouse instance that acts as the gangway
// intermediate authority for its clients.
type Embed struct {
	lh           *lighthouse.LightHouse
	backends     model.Backends
	subordinates *lhstorage.Subordinates
}

// New creates the embedded Lighthouse instance with the gangway custom
// in-memory storages and registers the fetch and listing endpoints. The
// subordinate store is seeded from the given client entries.
func New(cfg *config.Config, infos []model.ExtendedSubordinateInfo) (*Embed, error) {
	kv := lhstorage.NewKVStore()
	if err := seedKV(kv, cfg); err != nil {
		return nil, errors.Wrap(err, "could not seed lighthouse key value store")
	}
	authorityHints := lhstorage.NewAuthorityHints(cfg.Federation.AuthorityHints)
	subordinates := lhstorage.NewSubordinates(infos)
	backends := lhstorage.Backends(kv, authorityHints, subordinates)

	signingConf := lighthouse.SigningConf{
		KMS:              lighthouse.KMSFilesystem,
		PKBackend:        lighthouse.PKBackendFilesystem,
		AutoGenerateKeys: true,
	}
	signingConf.FileSystemBackend.KeyDir = cfg.Signing.KeyStorage

	lh, err := lighthouse.NewLightHouse(
		// Access logging is handled by gangway (logging.access); disable the
		// embedded Lighthouse's own fiber logger, which would otherwise default
		// to os.Stdout.
		lighthouse.ServerConf{AccessLogWriter: io.Discard},
		cfg.Federation.EntityID,
		signingConf,
		backends,
		lighthouse.AdminAPIOptions{Enabled: false},
		apistats.Config{Enabled: false},
	)
	if err != nil {
		return nil, errors.Wrap(err, "could not create embedded lighthouse instance")
	}
	if err = lh.AddFetchEndpoint(lighthouse.EndpointConf{Path: "/clients/fetch"}, subordinates); err != nil {
		return nil, errors.Wrap(err, "could not register fetch endpoint")
	}
	if err = lh.AddSubordinateListingEndpoint(
		lighthouse.EndpointConf{Path: oidcconst.ClientsPath}, subordinates, nil,
	); err != nil {
		return nil, errors.Wrap(err, "could not register subordinate listing endpoint")
	}
	return &Embed{
		lh:           lh,
		backends:     backends,
		subordinates: subordinates,
	}, nil
}

// Handler returns an http.HandlerFunc serving all embedded Lighthouse
// federation endpoints (entity configuration, fetch, listing).
func (e *Embed) Handler() http.HandlerFunc {
	return e.lh.HttpHandlerFunc()
}

// Subordinates returns the in-memory subordinate store used to enroll clients.
func (e *Embed) Subordinates() *lhstorage.Subordinates {
	return e.subordinates
}

// LightHouse returns the underlying Lighthouse instance.
func (e *Embed) LightHouse() *lighthouse.LightHouse {
	return e.lh
}

// ClearSubordinateCache invalidates the cached signed subordinate statement for
// the given entity id (used after federation key rotation).
func (e *Embed) ClearSubordinateCache(entityID string) {
	_ = cache.Delete(subordinateStatementCacheKey(entityID))
}

func seedKV(kv *lhstorage.KVStore, cfg *config.Config) error {
	if err := storage.SetSigningAlg(
		kv, storage.SigningAlgWithNbf{SigningAlg: cfg.Signing.Federation.DefaultAlg},
	); err != nil {
		return err
	}
	if err := storage.SetRSAKeyLen(kv, cfg.Signing.Federation.RSAKeyLen); err != nil {
		return err
	}
	return storage.SetKeyRotation(kv, cfg.Signing.Federation.KeyRotation)
}
