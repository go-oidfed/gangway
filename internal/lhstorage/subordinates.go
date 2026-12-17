package lhstorage

import (
	"errors"
	"sync"

	"github.com/go-oidfed/lighthouse/storage/model"
)

// errNotSupported is returned by the storage backend methods that the embedded
// Lighthouse never exercises in gangway's usage.
var errNotSupported = errors.New("operation not supported")

// Subordinates is an in-memory model.SubordinateStorageBackend. It is seeded
// once at construction (like AuthorityHints) from the clients file and can be
// refreshed via Seed after federation key rotation. The embedded Lighthouse
// only reads it: the fetch endpoint uses Get and the subordinate listing
// endpoint uses GetByStatus / GetByStatusAndAnyEntityType. Every other
// interface method is a no-op returning an error.
type Subordinates struct {
	mu   sync.RWMutex
	byID map[string]*model.ExtendedSubordinateInfo
}

// NewSubordinates creates a subordinate store pre-populated with the given
// entries.
func NewSubordinates(infos []model.ExtendedSubordinateInfo) *Subordinates {
	s := &Subordinates{
		byID: make(map[string]*model.ExtendedSubordinateInfo, len(infos)),
	}
	s.seed(infos)
	return s
}

// Seed replaces all entries. Gangway uses it to refresh the store after a
// client's federation keys are rotated. It is not part of the
// model.SubordinateStorageBackend interface.
func (s *Subordinates) Seed(infos []model.ExtendedSubordinateInfo) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seed(infos)
}

func (s *Subordinates) seed(infos []model.ExtendedSubordinateInfo) {
	s.byID = make(map[string]*model.ExtendedSubordinateInfo, len(infos))
	for i := range infos {
		cp := infos[i]
		s.byID[cp.EntityID] = &cp
	}
}

// Get implements model.SubordinateStorageBackend.
func (s *Subordinates) Get(entityID string) (*model.ExtendedSubordinateInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if info, ok := s.byID[entityID]; ok {
		return info, nil
	}
	return nil, nil
}

// GetByStatus implements model.SubordinateStorageBackend.
func (s *Subordinates) GetByStatus(status model.Status) ([]model.BasicSubordinateInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []model.BasicSubordinateInfo
	for _, info := range s.byID {
		if info.Status == status {
			out = append(out, info.BasicSubordinateInfo)
		}
	}
	return out, nil
}

// GetByStatusAndAnyEntityType implements model.SubordinateStorageBackend.
func (s *Subordinates) GetByStatusAndAnyEntityType(
	status model.Status, entityTypes []string,
) ([]model.BasicSubordinateInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []model.BasicSubordinateInfo
	for _, info := range s.byID {
		if info.Status != status {
			continue
		}
		if matchesAnyEntityType(info, entityTypes) {
			out = append(out, info.BasicSubordinateInfo)
		}
	}
	return out, nil
}

func matchesAnyEntityType(info *model.ExtendedSubordinateInfo, entityTypes []string) bool {
	if len(entityTypes) == 0 {
		return true
	}
	for _, t := range entityTypes {
		for _, et := range info.SubordinateEntityTypes {
			if et.EntityType == t {
				return true
			}
		}
	}
	return false
}

// Add implements model.SubordinateStorageBackend.
func (s *Subordinates) Add(_ model.ExtendedSubordinateInfo) error {
	return errNotSupported
}

// Update implements model.SubordinateStorageBackend.
func (s *Subordinates) Update(_ string, _ model.ExtendedSubordinateInfo) error {
	return errNotSupported
}

// Delete implements model.SubordinateStorageBackend.
func (s *Subordinates) Delete(_ string) error {
	return errNotSupported
}

// DeleteByDBID implements model.SubordinateStorageBackend.
func (s *Subordinates) DeleteByDBID(_ string) error {
	return errNotSupported
}

// UpdateStatus implements model.SubordinateStorageBackend.
func (s *Subordinates) UpdateStatus(_ string, _ model.Status) error {
	return errNotSupported
}

// UpdateStatusByDBID implements model.SubordinateStorageBackend.
func (s *Subordinates) UpdateStatusByDBID(_ string, _ model.Status) error {
	return errNotSupported
}

// UpdateJWKSByDBID implements model.SubordinateStorageBackend.
func (s *Subordinates) UpdateJWKSByDBID(_ string, _ model.JWKS) (*model.JWKS, error) {
	return nil, errNotSupported
}

// Enroll implements model.SubordinateStorageBackend. The embedded Lighthouse
// only reads its subordinates; enrollment happens through gangway's clients
// file (seeded via Seed), so this is a no-op.
func (s *Subordinates) Enroll(
	_ string, _ model.Status, _ model.JWKS, _ []model.SubordinateEntityType,
) error {
	return errNotSupported
}

// TransitionStatusByDBID implements model.SubordinateStorageBackend.
func (s *Subordinates) TransitionStatusByDBID(
	_ string, _ model.Status, _ model.Status,
) (bool, error) {
	return false, errNotSupported
}

// UpdateJWKSByEntityID implements model.SubordinateStorageBackend.
func (s *Subordinates) UpdateJWKSByEntityID(_ string, _ model.JWKS) error {
	return errNotSupported
}

// GetByDBID implements model.SubordinateStorageBackend.
func (s *Subordinates) GetByDBID(_ string) (*model.ExtendedSubordinateInfo, error) {
	return nil, errNotSupported
}

// GetByDBIDRaw implements model.SubordinateStorageBackend.
func (s *Subordinates) GetByDBIDRaw(_ string) (*model.ExtendedSubordinateInfo, error) {
	return nil, errNotSupported
}

// GetAll implements model.SubordinateStorageBackend.
func (s *Subordinates) GetAll() ([]model.BasicSubordinateInfo, error) {
	return nil, errNotSupported
}

// GetByEntityTypes implements model.SubordinateStorageBackend.
func (s *Subordinates) GetByEntityTypes(_ []string) ([]model.BasicSubordinateInfo, error) {
	return nil, errNotSupported
}

// GetByAnyEntityType implements model.SubordinateStorageBackend.
func (s *Subordinates) GetByAnyEntityType(_ []string) ([]model.BasicSubordinateInfo, error) {
	return nil, errNotSupported
}

// GetByStatusAndEntityTypes implements model.SubordinateStorageBackend.
func (s *Subordinates) GetByStatusAndEntityTypes(
	_ model.Status, _ []string,
) ([]model.BasicSubordinateInfo, error) {
	return nil, errNotSupported
}

// ListEnabledForJWKSRefresh implements model.SubordinateStorageBackend.
func (s *Subordinates) ListEnabledForJWKSRefresh() ([]model.ExtendedSubordinateInfo, error) {
	return nil, errNotSupported
}

// Load implements model.SubordinateStorageBackend.
func (s *Subordinates) Load() error {
	return errNotSupported
}

// ListAdditionalClaims implements model.SubordinateStorageBackend.
func (s *Subordinates) ListAdditionalClaims(_ string) ([]model.SubordinateAdditionalClaim, error) {
	return nil, errNotSupported
}

// SetAdditionalClaims implements model.SubordinateStorageBackend.
func (s *Subordinates) SetAdditionalClaims(
	_ string, _ []model.AddAdditionalClaim,
) ([]model.SubordinateAdditionalClaim, error) {
	return nil, errNotSupported
}

// CreateAdditionalClaim implements model.SubordinateStorageBackend.
func (s *Subordinates) CreateAdditionalClaim(
	_ string, _ model.AddAdditionalClaim,
) (*model.SubordinateAdditionalClaim, error) {
	return nil, errNotSupported
}

// GetAdditionalClaim implements model.SubordinateStorageBackend.
func (s *Subordinates) GetAdditionalClaim(
	_ string, _ string,
) (*model.SubordinateAdditionalClaim, error) {
	return nil, errNotSupported
}

// UpdateAdditionalClaim implements model.SubordinateStorageBackend.
func (s *Subordinates) UpdateAdditionalClaim(
	_ string, _ string, _ model.AddAdditionalClaim,
) (*model.SubordinateAdditionalClaim, error) {
	return nil, errNotSupported
}

// DeleteAdditionalClaim implements model.SubordinateStorageBackend.
func (s *Subordinates) DeleteAdditionalClaim(_ string, _ string) error {
	return errNotSupported
}

// compile-time check
var _ model.SubordinateStorageBackend = (*Subordinates)(nil)
