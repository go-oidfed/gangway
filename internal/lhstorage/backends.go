package lhstorage

import (
	"github.com/go-oidfed/lighthouse/storage/model"
)

// Backends assembles the model.Backends used by the embedded Lighthouse with
// the gangway-specific in-memory storages. Only the stores the embedded
// Lighthouse actually touches are provided; all other backends (trust marks,
// users, admin, stats, ...) are left nil, which the exercised Lighthouse code
// paths treat as "not configured".
func Backends(kv *KVStore, authorityHints *AuthorityHints, subordinates *Subordinates) model.Backends {
	return model.Backends{
		Subordinates:   subordinates,
		AuthorityHints: authorityHints,
		TrustMarkTypes: TrustMarkTypes{},
		KV:             kv,
	}
}
