package lhstorage

import (
	"encoding/json"
	"sync"

	"gorm.io/datatypes"

	"github.com/go-oidfed/lighthouse/storage/model"
)

// KVStore is an in-memory model.KeyValueStore.
type KVStore struct {
	mu sync.RWMutex
	m  map[string]datatypes.JSON
}

// NewKVStore creates an empty in-memory key value store.
func NewKVStore() *KVStore {
	return &KVStore{m: map[string]datatypes.JSON{}}
}

func kvKey(scope, key string) string {
	return scope + "\x00" + key
}

// Get implements model.KeyValueStore.
func (s *KVStore) Get(scope, key string) (datatypes.JSON, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if v, ok := s.m[kvKey(scope, key)]; ok {
		return v, nil
	}
	return nil, nil
}

// GetAs implements model.KeyValueStore.
func (s *KVStore) GetAs(scope, key string, out any) (bool, error) {
	v, err := s.Get(scope, key)
	if err != nil || v == nil {
		return false, err
	}
	if err = json.Unmarshal(v, out); err != nil {
		return false, err
	}
	return true, nil
}

// Set implements model.KeyValueStore.
func (s *KVStore) Set(scope, key string, value datatypes.JSON) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[kvKey(scope, key)] = value
	return nil
}

// SetAny implements model.KeyValueStore.
func (s *KVStore) SetAny(scope, key string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return s.Set(scope, key, datatypes.JSON(data))
}

// Delete implements model.KeyValueStore.
func (s *KVStore) Delete(scope, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, kvKey(scope, key))
	return nil
}

// compile-time check
var _ model.KeyValueStore = (*KVStore)(nil)
