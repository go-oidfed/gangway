package lhstorage

import (
	"sync"

	"github.com/go-oidfed/lighthouse/storage/model"
)

// AuthorityHints is an in-memory model.AuthorityHintsStore seeded from config.
// Only List() is used by the embedded Lighthouse (when building its entity
// configuration); all other interface methods are no-ops returning an error.
type AuthorityHints struct {
	mu    sync.RWMutex
	hints []model.AuthorityHint
}

// NewAuthorityHints creates an AuthorityHints store pre-populated with the
// given entity ids.
func NewAuthorityHints(entityIDs []string) *AuthorityHints {
	hints := make([]model.AuthorityHint, 0, len(entityIDs))
	for _, id := range entityIDs {
		hints = append(hints, model.AuthorityHint{EntityID: id})
	}
	return &AuthorityHints{hints: hints}
}

// List implements model.AuthorityHintsStore.
func (a *AuthorityHints) List() ([]model.AuthorityHint, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make([]model.AuthorityHint, len(a.hints))
	copy(out, a.hints)
	return out, nil
}

// Create implements model.AuthorityHintsStore.
func (a *AuthorityHints) Create(_ model.AddAuthorityHint) (*model.AuthorityHint, error) {
	return nil, errNotSupported
}

// Get implements model.AuthorityHintsStore.
func (a *AuthorityHints) Get(_ string) (*model.AuthorityHint, error) {
	return nil, errNotSupported
}

// Update implements model.AuthorityHintsStore.
func (a *AuthorityHints) Update(_ string, _ model.AddAuthorityHint) (*model.AuthorityHint, error) {
	return nil, errNotSupported
}

// Patch implements model.AuthorityHintsStore. Authority hints are seeded from
// gangway's config and never modified at runtime, so this is a no-op.
func (a *AuthorityHints) Patch(
	_ string, _ map[string]any,
) (*model.AuthorityHint, error) {
	return nil, errNotSupported
}

// Delete implements model.AuthorityHintsStore.
func (a *AuthorityHints) Delete(_ string) error {
	return errNotSupported
}

// compile-time check
var _ model.AuthorityHintsStore = (*AuthorityHints)(nil)
