package signing

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"github.com/lestrrat-go/jwx/v4/jwa"
	"github.com/pkg/errors"

	"github.com/go-oidfed/lib/jwx"
	"github.com/go-oidfed/lib/jwx/keymanagement/kms"

	"github.com/go-oidfed/gangway/internal/config"
	"github.com/go-oidfed/gangway/internal/oidcconst"
)

// ClientSigners holds the per-client signing keys and their KMS handles.
type ClientSigners struct {
	Federation    jwx.VersatileSigner
	OIDC          jwx.VersatileSigner
	federationKMS kms.KeyManagementSystem
	oidcKMS       kms.KeyManagementSystem
}

// Signers creates and caches per-client signing keys.
type Signers struct {
	keyStorage string
	fedConf    config.KeyTypeConf
	oidcConf   config.KeyTypeConf
	clients    map[string]*ClientSigners
	mu         sync.Mutex
	// federationRotationHook is invoked after a client's federation keys are
	// rotated, so the app can refresh the subordinate JWKS.
	federationRotationHook func(clientID string, jwks jwx.JWKS)
}

// New creates the Signers for the given signing config.
func New(cfg config.SigningConf) (*Signers, error) {
	ecLifetime := func() (time.Duration, error) { return 24 * time.Hour, nil }
	cfg.Federation.KeyRotation.EntityConfigurationLifetimeFunc = ecLifetime
	cfg.OIDC.KeyRotation.EntityConfigurationLifetimeFunc = ecLifetime
	return &Signers{
		keyStorage: cfg.KeyStorage,
		fedConf:    cfg.Federation,
		oidcConf:   cfg.OIDC,
		clients:    map[string]*ClientSigners{},
	}, nil
}

// SetFederationRotationHook registers a callback invoked after a client's
// federation keys are rotated.
func (s *Signers) SetFederationRotationHook(fn func(clientID string, jwks jwx.JWKS)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.federationRotationHook = fn
}

// Client returns (creating on first use) the signers for the client with the
// given id and entity id.
func (s *Signers) Client(id, entityID string) (*ClientSigners, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c, ok := s.clients[id]; ok {
		return c, nil
	}
	baseDir := filepath.Join(s.keyStorage, "clients", id)
	fedConf := s.fedConf
	if fedConf.KeyRotation.Enabled {
		fedConf.KeyRotation.Hooks = append(
			fedConf.KeyRotation.Hooks,
			func(ctx context.Context, event kms.KeyRotationEvent) error {
				if s.federationRotationHook != nil {
					s.federationRotationHook(id, event.NewJWKS)
				}
				return nil
			},
		)
	}
	fedSigner, fedKMS, err := s.createSigner(baseDir, "federation", entityID, fedConf)
	if err != nil {
		return nil, errors.Wrapf(err, "could not create federation signer for client '%s'", id)
	}
	oidcSigner, oidcKMS, err := s.createSigner(baseDir, "oidc", entityID, s.oidcConf)
	if err != nil {
		return nil, errors.Wrapf(err, "could not create oidc signer for client '%s'", id)
	}
	c := &ClientSigners{
		Federation:    fedSigner,
		OIDC:          oidcSigner,
		federationKMS: fedKMS,
		oidcKMS:       oidcKMS,
	}
	s.clients[id] = c
	return c, nil
}

func (s *Signers) createSigner(
	baseDir, typeID, entityID string, cfg config.KeyTypeConf,
) (jwx.VersatileSigner, kms.KeyManagementSystem, error) {
	algs := make([]jwa.SignatureAlgorithm, 0, len(cfg.Algs))
	for _, a := range cfg.Algs {
		alg, ok := jwa.LookupSignatureAlgorithm(a)
		if !ok {
			return nil, nil, errors.Errorf("invalid signing algorithm '%s'", a)
		}
		algs = append(algs, alg)
	}
	defaultAlg, ok := jwa.LookupSignatureAlgorithm(cfg.DefaultAlg)
	if !ok {
		return nil, nil, errors.Errorf("invalid default algorithm '%s'", cfg.DefaultAlg)
	}
	dir := filepath.Join(baseDir, typeID)
	rsaKeyLen := cfg.RSAKeyLen
	if rsaKeyLen == 0 {
		rsaKeyLen = oidcconst.DefaultRSAKeyLen
	}
	k, err := kms.NewFilesystemKMSAndPublicKeyStorage(
		kms.FilesystemKMSConfig{
			KMSConfig: kms.KMSConfig{
				GenerateKeys: true,
				Algs:         algs,
				DefaultAlg:   defaultAlg,
				RSAKeyLen:    rsaKeyLen,
				KeyRotation:  cfg.KeyRotation,
				EntityID:     entityID,
			},
			Dir:    dir,
			TypeID: typeID,
		},
	)
	if err != nil {
		return nil, nil, err
	}
	if err = k.Load(); err != nil {
		return nil, nil, err
	}
	signer := kms.KMSToVersatileSignerWithPKStorage(k, k.(*kms.FilesystemKMS).PKs)
	if cfg.KeyRotation.Enabled {
		if err = k.StartAutomaticRotation(); err != nil {
			return nil, nil, errors.Wrap(err, "could not start automatic key rotation")
		}
	}
	return signer, k, nil
}
