package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func search(l *Leaf, target string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	l.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
	return w
}

func TestEachLeafSearchesOnlyItsOwnDocs(t *testing.T) {
	tests := []struct {
		id   int
		word string
		want string
	}{
		{1, "cat", `["doc1","doc5"]`},
		{2, "cat", `["doc15"]`},
		{3, "cat", `["doc22","doc28"]`},
		{1, "dog", `["doc2","doc5"]`},
		{2, "dog", `[]`},
	}
	for _, tt := range tests {
		w := search(&Leaf{docs: allDocs[tt.id]}, "/search?q="+tt.word)
		if w.Code != http.StatusOK {
			t.Errorf("leaf %d, %q: status %d, want 200", tt.id, tt.word, w.Code)
		}
		if got := strings.TrimSpace(w.Body.String()); got != tt.want {
			t.Errorf("leaf %d, %q: got %s, want %s", tt.id, tt.word, got, tt.want)
		}
	}
}

func TestMissingWordIsRejected(t *testing.T) {
	if w := search(&Leaf{docs: allDocs[1]}, "/search"); w.Code != http.StatusBadRequest {
		t.Errorf("status %d, want 400", w.Code)
	}
}

func TestDelayMakesTheLeafSlow(t *testing.T) {
	const delay = 50 * time.Millisecond
	start := time.Now()
	search(&Leaf{docs: allDocs[1], delay: delay}, "/search?q=cat")
	if took := time.Since(start); took < delay {
		t.Errorf("answered in %s, want at least %s", took, delay)
	}
}
