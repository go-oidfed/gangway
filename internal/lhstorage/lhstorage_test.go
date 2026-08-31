package lhstorage

import (
	"testing"

	"github.com/go-oidfed/lighthouse/storage/model"
)

func TestKVStore(t *testing.T) {
	s := NewKVStore()
	if _, err := s.Get("scope", "missing"); err != nil {
		t.Fatal(err)
	}
	if found, err := s.GetAs("scope", "missing", &struct{}{}); err != nil || found {
		t.Fatalf("expected not found, got found=%v err=%v", found, err)
	}
	if err := s.SetAny("scope", "num", 42); err != nil {
		t.Fatal(err)
	}
	var n int
	found, err := s.GetAs("scope", "num", &n)
	if err != nil || !found || n != 42 {
		t.Fatalf("expected 42, got %d (found=%v err=%v)", n, found, err)
	}
	if err := s.Delete("scope", "num"); err != nil {
		t.Fatal(err)
	}
	found, err = s.GetAs("scope", "num", &n)
	if err != nil || found {
		t.Fatalf("expected deleted, got found=%v err=%v", found, err)
	}
}

func TestSubordinates(t *testing.T) {
	info := model.ExtendedSubordinateInfo{
		BasicSubordinateInfo: model.BasicSubordinateInfo{
			EntityID: "https://gw.example/clients/rp-1",
			SubordinateEntityTypes: []model.SubordinateEntityType{
				{EntityType: "openid_relying_party"},
			},
			Status: model.StatusActive,
		},
	}
	s := NewSubordinates([]model.ExtendedSubordinateInfo{info})

	got, err := s.Get("https://gw.example/clients/rp-1")
	if err != nil || got == nil {
		t.Fatalf("expected subordinate, got %v err=%v", got, err)
	}
	if got.Status != model.StatusActive {
		t.Fatalf("expected active status, got %v", got.Status)
	}

	active, err := s.GetByStatus(model.StatusActive)
	if err != nil || len(active) != 1 {
		t.Fatalf("expected 1 active subordinate, got %d err=%v", len(active), err)
	}

	byType, err := s.GetByStatusAndAnyEntityType(model.StatusActive, []string{"openid_relying_party"})
	if err != nil || len(byType) != 1 {
		t.Fatalf("expected 1 match by entity type, got %d err=%v", len(byType), err)
	}

	// re-seed with a different status takes effect
	info.Status = model.StatusBlocked
	s.Seed([]model.ExtendedSubordinateInfo{info})
	active, err = s.GetByStatus(model.StatusActive)
	if err != nil || len(active) != 0 {
		t.Fatalf("expected 0 active after re-seed, got %d err=%v", len(active), err)
	}

	// no-op methods must return an error
	if err := s.Add(model.ExtendedSubordinateInfo{}); err == nil {
		t.Fatal("Add should be a no-op returning an error")
	}
	if err := s.UpdateStatus("x", model.StatusBlocked); err == nil {
		t.Fatal("UpdateStatus should be a no-op returning an error")
	}
}
