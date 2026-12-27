// llm-alias: the operator asks OpenAI for a model name that was retired.
// This forwards every request unchanged, except that it swaps the model name.
// It goes away when the operator reads the model from its environment.
package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
)

func main() {
	upstream, _ := url.Parse("https://api.openai.com")
	model := os.Getenv("MODEL")
	if model == "" {
		model = "gpt-4.1"
	}
	p := httputil.NewSingleHostReverseProxy(upstream)
	direct := p.Director
	p.Director = func(r *http.Request) {
		direct(r)
		r.Host = upstream.Host
		if r.Method != http.MethodPost || r.Body == nil {
			return
		}
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 4<<20))
		var body map[string]any
		if json.Unmarshal(raw, &body) == nil {
			if _, ok := body["model"]; ok {
				body["model"] = model
				raw, _ = json.Marshal(body)
			}
		}
		r.Body = io.NopCloser(bytes.NewReader(raw))
		r.ContentLength = int64(len(raw))
		r.Header.Set("Content-Length", strconv.Itoa(len(raw)))
	}
	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	http.Handle("/", p)
	log.Printf("llm-alias: every request uses model %s", model)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
