package lhstorage

import (
	oidfed "github.com/go-oidfed/lib"

	"github.com/go-oidfed/lighthouse/storage/model"
)

// TrustMarkTypes is a no-op in-memory model.TrustMarkTypesStore. Gangway does
// not manage trust mark types; this stub only exists because the embedded
// Lighthouse dereferences the store when building its entity configuration.
type TrustMarkTypes struct{}

// OwnersByType implements model.TrustMarkTypesStore.
func (TrustMarkTypes) OwnersByType() (oidfed.TrustMarkOwners, error) {
	return nil, nil
}

// IssuersByType implements model.TrustMarkTypesStore.
func (TrustMarkTypes) IssuersByType() (oidfed.AllowedTrustMarkIssuers, error) {
	return nil, nil
}

// List implements model.TrustMarkTypesStore.
func (TrustMarkTypes) List() ([]model.TrustMarkType, error) {
	return nil, nil
}

// Create implements model.TrustMarkTypesStore.
func (TrustMarkTypes) Create(_ model.AddTrustMarkType) (*model.TrustMarkType, error) {
	return nil, nil
}

// Get implements model.TrustMarkTypesStore.
func (TrustMarkTypes) Get(_ string) (*model.TrustMarkType, error) {
	return nil, nil
}

// Update implements model.TrustMarkTypesStore.
func (TrustMarkTypes) Update(_ string, _ model.AddTrustMarkType) (*model.TrustMarkType, error) {
	return nil, nil
}

// Patch implements model.TrustMarkTypesStore. Gangway does not manage trust
// mark types, so this stub is a no-op.
func (TrustMarkTypes) Patch(_ string, _ model.PatchTrustMarkType) (*model.TrustMarkType, error) {
	return nil, nil
}

// Delete implements model.TrustMarkTypesStore.
func (TrustMarkTypes) Delete(_ string) error {
	return nil
}

// ListIssuers implements model.TrustMarkTypesStore.
func (TrustMarkTypes) ListIssuers(_ string) ([]model.TrustMarkIssuer, error) {
	return nil, nil
}

// SetIssuers implements model.TrustMarkTypesStore.
func (TrustMarkTypes) SetIssuers(_ string, _ []model.AddTrustMarkIssuer) ([]model.TrustMarkIssuer, error) {
	return nil, nil
}

// AddIssuer implements model.TrustMarkTypesStore.
func (TrustMarkTypes) AddIssuer(_ string, _ model.AddTrustMarkIssuer) ([]model.TrustMarkIssuer, error) {
	return nil, nil
}

// DeleteIssuerByID implements model.TrustMarkTypesStore.
func (TrustMarkTypes) DeleteIssuerByID(_ string, _ uint) ([]model.TrustMarkIssuer, error) {
	return nil, nil
}

// GetOwner implements model.TrustMarkTypesStore.
func (TrustMarkTypes) GetOwner(_ string) (*model.TrustMarkOwner, error) {
	return nil, nil
}

// CreateOwner implements model.TrustMarkTypesStore.
func (TrustMarkTypes) CreateOwner(_ string, _ model.AddTrustMarkOwner) (*model.TrustMarkOwner, error) {
	return nil, nil
}

// UpdateOwner implements model.TrustMarkTypesStore.
func (TrustMarkTypes) UpdateOwner(_ string, _ model.AddTrustMarkOwner) (*model.TrustMarkOwner, error) {
	return nil, nil
}

// DeleteOwner implements model.TrustMarkTypesStore.
func (TrustMarkTypes) DeleteOwner(_ string) error {
	return nil
}

// compile-time check
var _ model.TrustMarkTypesStore = TrustMarkTypes{}
