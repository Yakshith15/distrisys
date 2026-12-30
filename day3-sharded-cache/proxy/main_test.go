package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	hashring "github.com/Yakshith15/distrisys/day2-hash-ring"
)

// Each fake shard replies with its own address and the path it was asked for.
func TestForwardsToTheShardTheRingPicks(t *testing.T) {
	ring := hashring.New(1000)
	for range 3 {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "%s %s", r.Host, r.URL.Path)
		}))
		defer s.Close()
		ring.Add(strings.TrimPrefix(s.URL, "http://"))
	}
	proxy := &Proxy{picker: ring}

	used := map[string]bool{}
	for i := range 100 {
		path := fmt.Sprintf("/user:%d", i)
		w := httptest.NewRecorder()
		proxy.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

		want := ring.Get(path)
		if got := w.Header().Get("X-Shard"); got != want {
			t.Fatalf("%s: X-Shard is %q, want %q", path, got, want)
		}
		if body, _ := io.ReadAll(w.Body); !strings.HasSuffix(string(body), " "+path) {
			t.Fatalf("%s: shard was asked for the wrong path: %q", path, body)
		}
		used[want] = true
	}
	if len(used) != 3 {
		t.Fatalf("100 keys used %d shards, want 3", len(used))
	}
}

func TestPassesOn404(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	defer s.Close()
	ring := hashring.New(10)
	ring.Add(strings.TrimPrefix(s.URL, "http://"))

	w := httptest.NewRecorder()
	(&Proxy{picker: ring}).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/user:99", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want 404", w.Code)
	}
}

func TestNoShardsIs503(t *testing.T) {
	w := httptest.NewRecorder()
	(&Proxy{picker: hashring.New(10)}).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/user:5", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("got status %d, want 503", w.Code)
	}
}

func TestModPicker(t *testing.T) {
	m := &modPicker{shards: []string{"a", "b", "c"}}
	count := map[string]int{}
	for i := range 9000 {
		count[m.Get(fmt.Sprintf("/user:%d", i))]++
	}
	for _, s := range m.shards {
		if count[s] < 2700 || count[s] > 3300 {
			t.Errorf("shard %s has %d of 9000 keys, want about 3000", s, count[s])
		}
	}
}
