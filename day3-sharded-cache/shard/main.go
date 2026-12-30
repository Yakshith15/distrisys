package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"sync"
	"io"
)

type Cache struct {
	mu sync.RWMutex
	data map[string][]byte
}

func (c *Cache) ServeHTTP(w http.ResponseWriter, r *http.Request){
	key := r.URL.Path

	switch r.Method {
		case http.MethodGet:
			c.mu.RLock()
			value,ok := c.data[key]
			c.mu.RUnlock()
			if !ok {
				http.Error(w, "key not found", http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusOK)
			w.Write(value)

		case http.MethodPut:
			body,err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "error reading request body", http.StatusBadRequest)
				return
			}
			c.mu.Lock()
		c.data[key] = body
		c.mu.Unlock()
		w.WriteHeader(http.StatusOK)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main(){
	port := flag.Int("port",9001,"port to listen on")
	flag.Parse()
	cache := &Cache{data: make(map[string][]byte)}
	addr := fmt.Sprintf("localhost:%d", *port)
    log.Printf("cache listening on %s", addr)
    log.Fatal(http.ListenAndServe(addr, cache))
}