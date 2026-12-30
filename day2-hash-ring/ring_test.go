package hashring

import (
	"fmt"
	"slices"
	"testing"
)

func TestHash(t *testing.T) {
	// Worked out separately in Python, so it also proves the hash is stable
	// between runs.
	got := hash("user:5")
	want := uint64(9614147278627453212)
	if got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}

func TestAdd(t *testing.T) {
	r := New(3)
	r.Add("cache-1")
	r.Add("cache-2")

	if len(r.points) != 6 {
		t.Fatalf("got %d points, want 6", len(r.points))
	}
	if !slices.IsSorted(r.points) {
		t.Fatalf("points are not sorted: %v", r.points)
	}
	count := map[string]int{}
	for _, p := range r.points {
		count[r.owners[p]]++
	}
	if count["cache-1"] != 3 || count["cache-2"] != 3 {
		t.Fatalf("got points per node %v, want 3 each", count)
	}
}

func TestRemove(t *testing.T) {
	r := New(3)
	r.Add("cache-1")
	before := slices.Clone(r.points)

	r.Add("cache-2")
	r.Remove("cache-2")

	if !slices.Equal(r.points, before) {
		t.Fatalf("got points %v, want %v", r.points, before)
	}
	if len(r.owners) != 3 {
		t.Fatalf("got %d owners, want 3: %v", len(r.owners), r.owners)
	}
}

func TestGetEmptyRing(t *testing.T) {
	if got := New(3).Get("user:5"); got != "" {
		t.Fatalf("got %q, want an empty string", got)
	}
}

func TestGetWrapsAround(t *testing.T) {
	// Every real key hashes far past 80, so each one must wrap to point 20.
	r := &Ring{
		points: []uint64{20, 50, 80},
		owners: map[uint64]string{20: "cache-1", 50: "cache-2", 80: "cache-3"},
	}
	if got := r.Get("user:5"); got != "cache-1" {
		t.Fatalf("got %q, want cache-1", got)
	}
}

func TestGetIgnoresAddOrder(t *testing.T) {
	a := newRing(100, "cache-1", "cache-2", "cache-3")
	b := newRing(100, "cache-3", "cache-1", "cache-2")
	for i := range 10_000 {
		key := fmt.Sprintf("user:%d", i)
		if a.Get(key) != b.Get(key) {
			t.Fatalf("%s: got %s and %s", key, a.Get(key), b.Get(key))
		}
	}
}

// Shows the share of 100,000 keys each node gets. An even split is 33.3%.
func TestSpread(t *testing.T) {
	const keys = 100_000
	nodes := []string{"cache-1", "cache-2", "cache-3"}

	for _, vnodes := range []int{1, 10, 100, 1000} {
		r := newRing(vnodes, nodes...)
		count := map[string]int{}
		for i := range keys {
			count[r.Get(fmt.Sprintf("user:%d", i))]++
		}
		line := fmt.Sprintf("vnodes=%-5d", vnodes)
		for _, n := range nodes {
			share := 100 * float64(count[n]) / keys
			line += fmt.Sprintf("  %s %5.1f%%", n, share)
			if vnodes == 1000 && (share < 30 || share > 37) {
				t.Errorf("%s has %.1f%% of keys with 1000 vnodes, want 30-37%%", n, share)
			}
		}
		t.Log(line)
	}
}

func newRing(vnodes int, nodes ...string) *Ring {
	r := New(vnodes)
	for _, n := range nodes {
		r.Add(n)
	}
	return r
}
