// Counts how many cached keys are lost when a fourth cache server is added,
// first with hash % N, then with the ring. Run it from the repo root:
//
//	go run ./day3-sharded-cache/experiment
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	keys  = 10_000
	proxy = "localhost:9000"
)

var shards = []string{"localhost:9001", "localhost:9002", "localhost:9003", "localhost:9004"}

// Every program started and not yet stopped, so fail can stop them all.
var running = map[*exec.Cmd]bool{}

func main() {
	dir, err := os.MkdirTemp("", "experiment")
	check(err)
	defer os.RemoveAll(dir)
	for _, name := range []string{"shard", "proxy"} {
		out, err := exec.Command("go", "build", "-o", filepath.Join(dir, name), "./day3-sharded-cache/"+name).CombinedOutput()
		if err != nil {
			fail("building %s: %v\n%s", name, err, out)
		}
	}
	for _, mode := range []string{"mod", "ring"} {
		misses := run(dir, mode)
		fmt.Printf("%-4s  %5d of %d keys missed (%.1f%%)\n", mode, misses, keys, 100*float64(misses)/keys)
	}
}

func run(dir, mode string) int {
	for _, s := range shards {
		defer start(s, filepath.Join(dir, "shard"), "-port", port(s))()
	}

	stop := startProxy(dir, mode, shards[:3])
	for i := range keys {
		if code := send(http.MethodPut, i); code != http.StatusOK {
			fail("PUT user:%d: got status %d", i, code)
		}
	}
	for i := range keys {
		if code := send(http.MethodGet, i); code != http.StatusOK {
			fail("GET user:%d before adding a server: got status %d", i, code)
		}
	}
	stop()

	defer startProxy(dir, mode, shards)()
	misses := 0
	for i := range keys {
		switch code := send(http.MethodGet, i); code {
		case http.StatusOK:
		case http.StatusNotFound:
			misses++
		default:
			fail("GET user:%d: got status %d", i, code)
		}
	}
	return misses
}

func startProxy(dir, mode string, list []string) (stop func()) {
	return start(proxy, filepath.Join(dir, "proxy"), "-port", port(proxy), "-mode", mode, "-shards", strings.Join(list, ","))
}

// start runs a program and waits until it answers on addr.
func start(addr, bin string, args ...string) (stop func()) {
	if resp, err := http.Get("http://" + addr); err == nil {
		resp.Body.Close()
		fail("%s is already in use, stop that program first", addr)
	}
	cmd := exec.Command(bin, args...)
	check(cmd.Start())
	running[cmd] = true
	for range 100 {
		if resp, err := http.Get("http://" + addr); err == nil {
			resp.Body.Close()
			return func() { kill(cmd) }
		}
		time.Sleep(50 * time.Millisecond)
	}
	fail("%s did not start", addr)
	return nil
}

func send(method string, i int) int {
	req, err := http.NewRequest(method, fmt.Sprintf("http://%s/user:%d", proxy, i), strings.NewReader("x"))
	check(err)
	resp, err := http.DefaultClient.Do(req)
	check(err)
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return resp.StatusCode
}

func port(addr string) string { return addr[strings.LastIndex(addr, ":")+1:] }

func check(err error) {
	if err != nil {
		fail("%v", err)
	}
}

func kill(cmd *exec.Cmd) {
	cmd.Process.Kill()
	cmd.Wait()
	delete(running, cmd)
}

// fail stops every program this one started, then exits.
func fail(format string, args ...any) {
	for cmd := range running {
		kill(cmd)
	}
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
