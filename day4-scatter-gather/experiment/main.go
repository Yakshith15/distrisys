// Measures how long a search takes when one of three leaves is slow, with and
// without a timeout, and how many documents each search finds. Run it from the
// repo root:
//
//	go run ./day4-scatter-gather/experiment
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"time"
)

const (
	rootPort = 9100
	searches = 10
)

type Answer struct {
	Docs    []string
	Missing []string
}

// Every program started and not yet stopped, so fail can stop them all.
var running = map[*exec.Cmd]bool{}

func main() {
	dir, err := os.MkdirTemp("", "experiment")
	check(err)
	defer os.RemoveAll(dir)
	for _, name := range []string{"leaf", "root"} {
		out, err := exec.Command("go", "build", "-o", filepath.Join(dir, name), "./day4-scatter-gather/"+name).CombinedOutput()
		if err != nil {
			fail("building %s: %v\n%s", name, err, out)
		}
	}

	fmt.Printf("%d searches for \"cat\" in each case\n\n", searches)
	fmt.Printf("%-32s %12s %6s %9s\n", "case", "median time", "docs", "missing")
	run(dir, "all leaves fast, no timeout", "0s", "0s")
	run(dir, "leaf 3 takes 2s, no timeout", "2s", "0s")
	run(dir, "leaf 3 takes 2s, 200ms timeout", "2s", "200ms")
}

func run(dir, name, delay, timeout string) {
	leaf := filepath.Join(dir, "leaf")
	defer start(9101, leaf, "-id", "1")()
	defer start(9102, leaf, "-id", "2")()
	defer start(9103, leaf, "-id", "3", "-delay", delay)()
	defer start(rootPort, filepath.Join(dir, "root"), "-timeout", timeout)()

	var times []time.Duration
	var first Answer
	for i := range searches {
		begin := time.Now()
		answer := search()
		times = append(times, time.Since(begin))
		if i == 0 {
			first = answer
		} else if !slices.Equal(answer.Docs, first.Docs) || !slices.Equal(answer.Missing, first.Missing) {
			fail("%s: answers differ: %v and %v", name, first, answer)
		}
	}
	slices.Sort(times)
	median := (times[(searches-1)/2] + times[searches/2]) / 2
	fmt.Printf("%-32s %10.1fms %6d %9d\n", name, float64(median.Microseconds())/1000, len(first.Docs), len(first.Missing))
}

func search() Answer {
	resp, err := http.Get(fmt.Sprintf("http://localhost:%d/search?q=cat", rootPort))
	check(err)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fail("search: got status %d", resp.StatusCode)
	}
	var answer Answer
	check(json.NewDecoder(resp.Body).Decode(&answer))
	return answer
}

// start runs a program and waits until it answers on its port.
func start(port int, bin string, args ...string) (stop func()) {
	addr := fmt.Sprintf("http://localhost:%d", port)
	if resp, err := http.Get(addr); err == nil {
		resp.Body.Close()
		fail("port %d is already in use, stop that program first", port)
	}
	cmd := exec.Command(bin, append(args, "-port", strconv.Itoa(port))...)
	check(cmd.Start())
	running[cmd] = true
	for range 100 {
		if resp, err := http.Get(addr); err == nil {
			resp.Body.Close()
			return func() { kill(cmd) }
		}
		time.Sleep(50 * time.Millisecond)
	}
	fail("port %d did not start answering", port)
	return nil
}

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
