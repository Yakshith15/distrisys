package main

import (
        "encoding/json"
        "flag"
        "fmt"
        "log"
        "net/http"
        "strings"
        "time"
)

type Doc struct {
        Name string
        Text string
}

type Leaf struct {
        docs  []Doc
        delay time.Duration
}

var allDocs = map[int][]Doc{
        1: {{"doc1", "the cat sat"}, {"doc2", "a big dog"}, {"doc5", "cat and dog"}},
        2: {{"doc12", "a red bird"}, {"doc15", "my cat sleeps"}},
        3: {{"doc22", "cat food"}, {"doc25", "dog food"}, {"doc28", "one more cat"}},
}

func (l *Leaf) ServeHTTP(w http.ResponseWriter, r *http.Request) {
        // you write this part
        time.Sleep(l.delay)
        query := r.URL.Query().Get("q")
        if query == "" {
				http.Error(w, "missing query parameter 'q'", http.StatusBadRequest)
				return
		}
		foundDocs := []string{}
		for _, doc := range l.docs {
			if strings.Contains(doc.Text, query) {
				foundDocs = append(foundDocs, doc.Name)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(foundDocs)
}

func main() {
        port := flag.Int("port", 9101, "port to listen on")
        id := flag.Int("id", 1, "which documents to hold: 1, 2 or 3")
        delay := flag.Duration("delay", 0, "wait before answering, e.g. 2s")
        flag.Parse()

        leaf := &Leaf{docs: allDocs[*id], delay: *delay}
        addr := fmt.Sprintf("localhost:%d", *port)
        log.Printf("leaf %d listening on %s, delay %s", *id, addr, *delay)
        log.Fatal(http.ListenAndServe(addr, leaf))
}