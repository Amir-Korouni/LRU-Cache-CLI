package cache

import (
	"reflect"
	"testing"
)

// assertCacheInvariant checks whether the Hash Map and Doubly Linked List
// contain the same nodes and maintain consistent links.
func assertCacheInvariant(t *testing.T, c *Cache) {
	t.Helper()

	if len(c.Items) != c.List.Len {
		t.Fatalf(
			"Cache invariant violated: map has %d items, list has %d nodes",
			len(c.Items),
			c.List.Len,
		)
	}

	count := 0
	var previous *Node

	for current := c.List.Head; current != nil; current = current.Next {
		count++

		// Check whether the previous pointer is correct.
		if current.Prev != previous {
			t.Fatalf("Invalid Prev pointer for key %q", current.Key)
		}

		// Check whether the current node exists in the Hash Map.
		mappedNode, exists := c.Items[current.Key]

		if !exists {
			t.Fatalf("Key %q exists in the list but not in the map", current.Key)
		}

		// Both structures must reference the same Node.
		if mappedNode != current {
			t.Fatalf("Map and List reference different nodes for key %q", current.Key)
		}

		previous = current
	}

	// Check whether the last visited node is the Tail.
	if previous != c.List.Tail {
		t.Fatal("Tail pointer is incorrect")
	}

	// Check the actual number of nodes.
	if count != c.List.Len {
		t.Fatalf("Expected %d nodes, got %d", c.List.Len, count)
	}
}

// TestNewCache checks whether the cache is initialized correctly.
func TestNewCache(t *testing.T) {
	cache := NewCache(3)

	if cache == nil {
		t.Fatal("Expected a valid cache, got nil")
	}

	if cache.Capacity != 3 {
		t.Errorf("Expected capacity 3, got %d", cache.Capacity)
	}

	if cache.Items == nil {
		t.Fatal("Expected initialized map, got nil")
	}

	if cache.List == nil {
		t.Fatal("Expected initialized list, got nil")
	}

	assertCacheInvariant(t, cache)
}

// TestNewCacheInvalidCapacity checks whether invalid capacities are rejected.
func TestNewCacheInvalidCapacity(t *testing.T) {
	tests := []int{0, -1, -10}

	for _, capacity := range tests {
		t.Run("Invalid capacity", func(t *testing.T) {
			cache := NewCache(capacity)

			if cache != nil {
				t.Errorf("Expected nil cache for capacity %d", capacity)
			}
		})
	}
}

// TestSet checks whether new entries are inserted at the MRU position.
func TestSet(t *testing.T) {
	cache := NewCache(3)

	cache.Set("A", "100")
	cache.Set("B", "200")

	if len(cache.Items) != 2 {
		t.Fatalf("Expected 2 items, got %d", len(cache.Items))
	}

	if cache.List.Head.Key != "B" {
		t.Errorf("Expected B at Head, got %s", cache.List.Head.Key)
	}

	if cache.List.Tail.Key != "A" {
		t.Errorf("Expected A at Tail, got %s", cache.List.Tail.Key)
	}

	assertCacheInvariant(t, cache)
}

// TestSetUpdate checks whether updating an existing key changes its value
// without creating a duplicate node.
func TestSetUpdate(t *testing.T) {
	cache := NewCache(3)

	cache.Set("A", "100")
	cache.Set("B", "200")

	cache.Set("A", "999")

	value, exists := cache.Get("A")

	if !exists {
		t.Fatal("Expected key A to exist")
	}

	if value != "999" {
		t.Errorf("Expected value 999, got %s", value)
	}

	if len(cache.Items) != 2 {
		t.Errorf("Expected 2 items, got %d", len(cache.Items))
	}

	if cache.List.Head.Key != "A" {
		t.Errorf("Expected A to become MRU, got %s", cache.List.Head.Key)
	}

	assertCacheInvariant(t, cache)
}

// TestGet checks whether existing and missing keys are handled correctly.
func TestGet(t *testing.T) {
	cache := NewCache(3)

	cache.Set("A", "100")

	value, exists := cache.Get("A")

	if !exists {
		t.Fatal("Expected key A to exist")
	}

	if value != "100" {
		t.Errorf("Expected 100, got %s", value)
	}

	_, exists = cache.Get("Missing")

	if exists {
		t.Error("Expected Missing key not to exist")
	}

	assertCacheInvariant(t, cache)
}

// TestGetUpdatesRecency checks whether accessing an entry moves it to MRU.
func TestGetUpdatesRecency(t *testing.T) {
	cache := NewCache(3)

	cache.Set("A", "100")
	cache.Set("B", "200")
	cache.Set("C", "300")

	// Access A to make it the most recently used entry.
	cache.Get("A")

	if cache.List.Head.Key != "A" {
		t.Errorf("Expected A at Head, got %s", cache.List.Head.Key)
	}

	if cache.List.Tail.Key != "B" {
		t.Errorf("Expected B at Tail, got %s", cache.List.Tail.Key)
	}

	assertCacheInvariant(t, cache)
}

// TestEviction checks whether the least recently used entry is removed
// when the cache exceeds its capacity.
func TestEviction(t *testing.T) {
	cache := NewCache(3)

	cache.Set("A", "100")
	cache.Set("B", "200")
	cache.Set("C", "300")

	// Access A so that B becomes the least recently used entry.
	cache.Get("A")

	// Adding D should evict B.
	cache.Set("D", "400")

	if _, exists := cache.Items["B"]; exists {
		t.Error("Expected B to be evicted")
	}

	if _, exists := cache.Items["A"]; !exists {
		t.Error("Expected A to remain in the cache")
	}

	if _, exists := cache.Items["C"]; !exists {
		t.Error("Expected C to remain in the cache")
	}

	if _, exists := cache.Items["D"]; !exists {
		t.Error("Expected D to exist in the cache")
	}

	if len(cache.Items) != 3 {
		t.Errorf("Expected 3 items, got %d", len(cache.Items))
	}

	if cache.List.Head.Key != "D" {
		t.Errorf("Expected D to be MRU, got %s", cache.List.Head.Key)
	}

	if cache.List.Tail.Key != "C" {
		t.Errorf("Expected C to be LRU, got %s", cache.List.Tail.Key)
	}

	assertCacheInvariant(t, cache)
}

// TestDelete checks whether an entry is removed from both structures.
func TestDelete(t *testing.T) {
	cache := NewCache(3)

	cache.Set("A", "100")
	cache.Set("B", "200")

	value, exists := cache.Delete("A")

	if !exists {
		t.Fatal("Expected A to be deleted")
	}

	if value != "100" {
		t.Errorf("Expected deleted value 100, got %s", value)
	}

	if _, exists := cache.Items["A"]; exists {
		t.Error("Expected A to be removed from the map")
	}

	if cache.List.Len != 1 {
		t.Errorf("Expected list length 1, got %d", cache.List.Len)
	}

	// Deleting a missing key should return false.
	_, exists = cache.Delete("Missing")

	if exists {
		t.Error("Expected false when deleting a missing key")
	}

	assertCacheInvariant(t, cache)
}

// TestClear checks whether all entries are removed while capacity is preserved.
func TestClear(t *testing.T) {
	cache := NewCache(3)

	cache.Set("A", "100")
	cache.Set("B", "200")
	cache.Set("C", "300")

	cache.Clear()

	if len(cache.Items) != 0 {
		t.Errorf("Expected empty map, got %d items", len(cache.Items))
	}

	if cache.List.Head != nil || cache.List.Tail != nil {
		t.Error("Expected Head and Tail to be nil")
	}

	if cache.List.Len != 0 {
		t.Errorf("Expected list length 0, got %d", cache.List.Len)
	}

	if cache.Capacity != 3 {
		t.Errorf("Expected capacity to remain 3, got %d", cache.Capacity)
	}

	assertCacheInvariant(t, cache)
}

// TestState checks whether cache statistics are calculated correctly.
func TestState(t *testing.T) {
	cache := NewCache(5)

	cache.Set("A", "100")
	cache.Set("B", "200")

	stats := cache.State()

	if stats.Capacity != 5 {
		t.Errorf("Expected capacity 5, got %d", stats.Capacity)
	}

	if stats.CurrentSize != 2 {
		t.Errorf("Expected current size 2, got %d", stats.CurrentSize)
	}

	if stats.AvailableSpace != 3 {
		t.Errorf("Expected available space 3, got %d", stats.AvailableSpace)
	}

	assertCacheInvariant(t, cache)
}

// TestEntries checks whether entries are returned in MRU-to-LRU order.
func TestEntries(t *testing.T) {
	cache := NewCache(3)

	cache.Set("A", "100")
	cache.Set("B", "200")
	cache.Set("C", "300")

	entries := cache.Entries()

	expected := []CacheEntryStruct{
		{Key: "C", Value: "300", Position: "MRU"},
		{Key: "B", Value: "200", Position: "Unknown"},
		{Key: "A", Value: "100", Position: "LRU"},
	}

	if !reflect.DeepEqual(entries, expected) {
		t.Errorf("Expected entries:\n%+v\nGot:\n%+v", expected, entries)
	}

	assertCacheInvariant(t, cache)
}

// TestEntriesSingleNode checks the position of an entry
// when it is both the Head and the Tail.
func TestEntriesSingleNode(t *testing.T) {
	cache := NewCache(1)

	cache.Set("A", "100")

	entries := cache.Entries()

	expected := []CacheEntryStruct{
		{Key: "A", Value: "100", Position: "MRU/LRU"},
	}

	if !reflect.DeepEqual(entries, expected) {
		t.Errorf("Expected %+v, got %+v", expected, entries)
	}
}

// TestEntriesEmptyCache checks whether Entries returns an empty slice
// when the cache has no entries.
func TestEntriesEmptyCache(t *testing.T) {
	cache := NewCache(3)

	entries := cache.Entries()

	if len(entries) != 0 {
		t.Errorf("Expected 0 entries, got %d", len(entries))
	}
}
