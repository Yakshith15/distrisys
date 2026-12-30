package main

import (
		"flag"
        "fmt"
        "hash/crc32"
        "log"
        "net/http"
        "net/http/httputil"
        "net/url"
        "strings"
        hashring "github.com/Yakshith15/distrisys/day2-hash-ring"
)
type Picker interface {
        Get(key string) string
}

type modPicker struct {
        shards []string
}

func (m *modPicker) Get(key string) string {
        h := crc32.ChecksumIEEE([]byte(key))
        i := h % uint32(len(m.shards))
        return m.shards[i]
}

type Proxy struct {
        picker Picker
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
        shard := p.picker.Get(r.URL.Path)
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
        mode := flag.String("mode", "ring", "ring or mod")
        flag.Parse()

        list := strings.Split(*shards, ",")

        var picker Picker
        if *mode == "mod" {
                picker = &modPicker{shards: list}
        } else {
                ring := hashring.New(1000)
                for _, shard := range list {
                        ring.Add(shard)
                }
                picker = ring
        }

        addr := fmt.Sprintf("localhost:%d", *port)
        log.Printf("proxy listening on %s, mode: %s, shards: %s", addr, *mode, *shards)
        log.Fatal(http.ListenAndServe(addr, &Proxy{picker: picker}))
}