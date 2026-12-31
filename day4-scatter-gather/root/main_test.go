package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeLeaf starts a server that waits, then always sends the same body.
func fakeLeaf(t *testing.T, delay time.Duration, status int, body string) string {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

func search(rt *Root, target string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	rt.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
	return w
}

func checkBody(t *testing.T, w *httptest.ResponseRecorder, want string) {
	t.Helper()
	if w.Code != http.StatusOK {
		t.Errorf("status %d, want 200", w.Code)
	}
	if got := strings.TrimSpace(w.Body.String()); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestJoinsAllLeavesInOrder(t *testing.T) {
	rt := &Root{leaves: []string{
		fakeLeaf(t, 30*time.Millisecond, 200, `["doc1","doc5"]`),
		fakeLeaf(t, 0, 200, `["doc15"]`),
		fakeLeaf(t, 0, 200, `["doc22","doc28"]`),
	}}
	checkBody(t, search(rt, "/search?q=cat"),
		`{"docs":["doc1","doc5","doc15","doc22","doc28"],"missing":[]}`)
}

func TestLeafThatFindsNothingIsNotMissing(t *testing.T) {
	rt := &Root{leaves: []string{
		fakeLeaf(t, 0, 200, `["doc2"]`),
		fakeLeaf(t, 0, 200, `[]`),
	}}
	checkBody(t, search(rt, "/search?q=dog"), `{"docs":["doc2"],"missing":[]}`)
}

func TestBrokenLeavesAreReportedAsMissing(t *testing.T) {
	stopped := httptest.NewServer(http.NotFoundHandler())
	stopped.Close()
	failing := fakeLeaf(t, 0, 500, `oops`)

	rt := &Root{leaves: []string{fakeLeaf(t, 0, 200, `["doc1"]`), stopped.URL, failing}}
	checkBody(t, search(rt, "/search?q=cat"),
		fmt.Sprintf(`{"docs":["doc1"],"missing":[%q,%q]}`, stopped.URL, failing))
}

func TestAsksAllLeavesAtTheSameTime(t *testing.T) {
	const delay = 200 * time.Millisecond
	rt := &Root{}
	for range 5 {
		rt.leaves = append(rt.leaves, fakeLeaf(t, delay, 200, `[]`))
	}
	start := time.Now()
	search(rt, "/search?q=cat")
	if took := time.Since(start); took > 2*delay {
		t.Errorf("5 leaves of %s took %s, so they were not asked together", delay, took)
	}
}

func TestQueryIsPassedOnSafely(t *testing.T) {
	got := make(chan string, 1)
	leaf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.URL.Query().Get("q")
		fmt.Fprint(w, `[]`)
	}))
	defer leaf.Close()
	search(&Root{leaves: []string{leaf.URL}}, "/search?q=big+dog%26cat")
	if q := <-got; q != "big dog&cat" {
		t.Errorf("leaf received %q, want %q", q, "big dog&cat")
	}
}

func TestMissingWordIsRejected(t *testing.T) {
	if w := search(&Root{}, "/search"); w.Code != http.StatusBadRequest {
		t.Errorf("status %d, want 400", w.Code)
	}
}

func TestSlowLeafIsLeftOutAfterTheTimeout(t *testing.T) {
	slow := fakeLeaf(t, time.Second, 200, `["doc22"]`)
	rt := &Root{
		leaves:  []string{fakeLeaf(t, 0, 200, `["doc1"]`), slow},
		timeout: 100 * time.Millisecond,
	}
	start := time.Now()
	w := search(rt, "/search?q=cat")
	if took := time.Since(start); took > 500*time.Millisecond {
		t.Errorf("took %s, want about 100ms", took)
	}
	checkBody(t, w, fmt.Sprintf(`{"docs":["doc1"],"missing":[%q]}`, slow))
}

func TestZeroTimeoutWaitsForTheSlowLeaf(t *testing.T) {
	rt := &Root{leaves: []string{fakeLeaf(t, 300*time.Millisecond, 200, `["doc22"]`)}}
	checkBody(t, search(rt, "/search?q=cat"), `{"docs":["doc22"],"missing":[]}`)
}
