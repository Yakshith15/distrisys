package main


import (
        "encoding/json"
        "flag"
        "fmt"
        "log"
        "net/http"
        "net/url"
        "strings"
        "sync"
        "time"
)

type Root struct {
	leaves []string
	timeout time.Duration
}

type Result struct {
	docs []string
	err error
}

type Answer struct{
	Docs []string `json:"docs"`
	Missing []string `json:"missing"`
}

func (rt *Root) askLeaf(leaf, query string) ([]string,error){
	client := http.Client{Timeout: rt.timeout}
	resp,err := client.Get(leaf+"/search?q="+url.QueryEscape(query))
	if err != nil{
		return nil,err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK{
		return nil, fmt.Errorf("leaf %s returned status %d", leaf, resp.StatusCode)
	}
	var docs []string
	err = json.NewDecoder(resp.Body).Decode(&docs)
	return docs,err
}

func (rt *Root) ServeHTTP(w http.ResponseWriter, r *http.Request) {
        // you write this part
        query := r.URL.Query().Get("q")
        if query == "" {
				http.Error(w, "missing query parameter 'q'", http.StatusBadRequest)
				return
		}
		results := make([]Result, len(rt.leaves))
		var wg sync.WaitGroup
		for i,leaf := range rt.leaves{
			wg.Go(func (){
				docs,err := rt.askLeaf(leaf,query)
				results[i]= Result{docs: docs, err: err}
			})
		}
		wg.Wait()
		answer := Answer{Docs: []string{}, Missing: []string{}}
		for i,res := range results {
			if res.err != nil{
				answer.Missing = append(answer.Missing, rt.leaves[i])
				continue
			}
			answer.Docs = append(answer.Docs, res.docs...)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(answer)
}

func main() {
        port := flag.Int("port", 9100, "port to listen on")
        leaves := flag.String("leaves", "http://localhost:9101,http://localhost:9102,http://localhost:9103", "comma-separated leaf URLs")
        timeout := flag.Duration("timeout", 0, "longest wait for each leaf, e.g. 200ms (0 = wait forever)")
        flag.Parse()

        root := &Root{leaves: strings.Split(*leaves, ","), timeout: *timeout}
        addr := fmt.Sprintf("localhost:%d", *port)
        log.Printf("root listening on %s, leaves %v", addr, root.leaves)
        log.Fatal(http.ListenAndServe(addr, root))
}
