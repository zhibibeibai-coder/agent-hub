package session

import "testing"

func TestMemoryManagerCreateStoreKeepsDistinctInventory(t *testing.T) {
	mm, err := NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	first, err := mm.CreateStore("first", "first memory")
	if err != nil {
		t.Fatal(err)
	}
	second, err := mm.CreateStore("second", "second memory")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID {
		t.Fatalf("stores should have distinct ids, both got %q", first.ID)
	}
	if stores := mm.ListStores(); len(stores) != 2 {
		t.Fatalf("expected two stores in inventory, got %d: %#v", len(stores), stores)
	}
}

func TestMemoryManagerUniqueMemoryStoreIDHandlesClockCollision(t *testing.T) {
	mm := &MemoryManager{stores: map[string]*MemoryStore{
		"mem-7":   {ID: "mem-7"},
		"mem-7-1": {ID: "mem-7-1"},
	}}

	if got := mm.uniqueMemoryStoreIDLocked(7); got != "mem-7-2" {
		t.Fatalf("expected collision-safe memory store id, got %q", got)
	}
}
