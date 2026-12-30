package main

import (
		"flag"
        "fmt"
        "log"
        "net/http"
        "net/http/httputil"
        "net/url"
        "strings"
        hashring "github.com/Yakshith15/distrisys/day2-hash-ring"
)
type Proxy struct {
        ring *hashring.Ring
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
        shard := p.ring.Get(r.URL.Path)
        if shard == "" {
			http.Error(w, "no shards available", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("X-Shard", shard)
		target := &url.URL{Scheme: "http", Host: shard}
		httputil.NewSingleHostReverseProxy(target).ServeHTTP(w, r)
		
}

func main() {
        port := flag.Int("port", 9000, "port to listen on")
        shards := flag.String("shards", "localhost:9001,localhost:9002,localhost:9003", "cache servers, separated by commas")
        flag.Parse()

        ring := hashring.New(1000)
        for _, shard := range strings.Split(*shards, ",") {
        	ring.Add(shard)
        }
        addr := fmt.Sprintf("localhost:%d", *port)
        log.Printf("proxy listening on %s, shards: %s", addr, *shards)
        log.Fatal(http.ListenAndServe(addr, &Proxy{ring: ring}))
}