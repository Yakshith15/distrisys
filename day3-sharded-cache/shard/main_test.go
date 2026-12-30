package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func send(c *Cache, method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	c.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func TestPutThenGet(t *testing.T) {
	c := &Cache{data: make(map[string][]byte)}

	if w := send(c, http.MethodPut, "/user:5", "Asha"); w.Code != http.StatusOK {
		t.Fatalf("PUT: got status %d, want 200", w.Code)
	}
	w := send(c, http.MethodGet, "/user:5", "")
	if w.Code != http.StatusOK || w.Body.String() != "Asha" {
		t.Fatalf("GET: got %d %q, want 200 \"Asha\"", w.Code, w.Body.String())
	}
}

func TestMissingKeyIs404(t *testing.T) {
	c := &Cache{data: make(map[string][]byte)}
	if w := send(c, http.MethodGet, "/user:99", ""); w.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want 404", w.Code)
	}
}

func TestOtherMethodsAre405(t *testing.T) {
	c := &Cache{data: make(map[string][]byte)}
	if w := send(c, http.MethodDelete, "/user:5", ""); w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got status %d, want 405", w.Code)
	}
}

// Run with -race to check that the lock protects the map.
func TestManyRequestsAtOnce(t *testing.T) {
	c := &Cache{data: make(map[string][]byte)}
	var wg sync.WaitGroup
	for i := range 200 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			path := fmt.Sprintf("/user:%d", i)
			send(c, http.MethodPut, path, "x")
			if w := send(c, http.MethodGet, path, ""); w.Code != http.StatusOK {
				t.Errorf("%s: got status %d, want 200", path, w.Code)
			}
		}()
	}
	wg.Wait()
}
