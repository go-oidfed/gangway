package entity

import (
	"github.com/go-oidfed/lighthouse/storage/model"
	"github.com/pkg/errors"

	"github.com/go-oidfed/gangway/internal/config"
	"github.com/go-oidfed/gangway/internal/signing"
)

// Manager holds all client entities and supports lookup by downstream client_id.
type Manager struct {
	baseURL  string
	byID     map[string]*ClientEntity
	byEntity map[string]*ClientEntity
}

// NewManager creates the client entities from the given client configurations.
func NewManager(
	baseURL string,
	signers *signing.Signers,
	clientsCfg []*config.ClientConfig,
	oidcAlgs []string,
	oidcDefaultAlg string,
) (*Manager, error) {
	m := &Manager{
		baseURL:  baseURL,
		byID:     map[string]*ClientEntity{},
		byEntity: map[string]*ClientEntity{},
	}
	for _, cfg := range clientsCfg {
		c, err := NewClientEntity(cfg, baseURL, signers, oidcAlgs, oidcDefaultAlg)
		if err != nil {
			return nil, errors.Wrapf(err, "could not create client entity '%s'", cfg.ID)
		}
		m.byID[cfg.ID] = c
		m.byEntity[c.EntityID()] = c
	}
	return m, nil
}

// Lookup returns the client entity for a downstream client_id, which can be
// either the short client id or the full entity id. Returns nil if unknown.
func (m *Manager) Lookup(clientID string) *ClientEntity {
	if c, ok := m.byID[clientID]; ok {
		return c
	}
	return m.byEntity[clientID]
}

// All returns all client entities.
func (m *Manager) All() []*ClientEntity {
	out := make([]*ClientEntity, 0, len(m.byID))
	for _, c := range m.byID {
		out = append(out, c)
	}
	return out
}

// SubordinateInfos builds the subordinate entries for all clients. These are
// used to seed the embedded Lighthouse subordinate store (serving the fetch and
// listing endpoints) and to refresh it after federation key rotation.
func (m *Manager) SubordinateInfos() ([]model.ExtendedSubordinateInfo, error) {
	infos := make([]model.ExtendedSubordinateInfo, 0, len(m.byID))
	for _, c := range m.All() {
		info, err := c.SubordinateInfo()
		if err != nil {
			return nil, errors.Wrapf(err, "could not build subordinate info for client '%s'", c.cfg.ID)
		}
		infos = append(infos, info)
	}
	return infos, nil
}
