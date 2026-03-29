package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"
)

const (
	defaultPort    = "8080"
	defaultBaseURL = "https://www.reddit.com"
	defaultUA      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	baseURL := os.Getenv("REDDIT_BASE_URL")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// CORS headers for browser usage
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Only proxy requests that look like Reddit API calls
		if !strings.HasSuffix(r.URL.Path, ".json") {
			http.Error(w, "only .json endpoints are proxied\n", http.StatusBadRequest)
			return
		}

		target, err := url.Parse(baseURL)
		if err != nil {
			http.Error(w, "bad base URL config", http.StatusInternalServerError)
			return
		}
		target.Path = path.Join(target.Path, r.URL.Path)
		target.RawQuery = r.URL.RawQuery

		// Add after= parameter support for pagination via query
		// Preserve query params and auto-add raw_json=1 for cleaner output
		q := r.URL.Query()
		if q.Get("raw_json") == "" {
			q.Set("raw_json", "1")
		}
		target.RawQuery = q.Encode()

		outReq, err := http.NewRequest("GET", target.String(), nil)
		if err != nil {
			http.Error(w, fmt.Sprintf("bad request: %v", err), http.StatusBadRequest)
			return
		}

		outReq.Header.Set("User-Agent", defaultUA)
		outReq.Header.Set("Accept", "application/json")
		outReq.Header.Set("Accept-Language", "en-US,en;q=0.9")
		// Reddit sometimes requires a cookie to return JSON instead of HTML
		if cookie := os.Getenv("REDDIT_COOKIE"); cookie != "" {
			outReq.Header.Set("Cookie", cookie)
		}

		client := &http.Client{Timeout: 15 * time.Second}
		resp, err := client.Do(outReq)
		if err != nil {
			log.Printf("error fetching %s: %v", target.String(), err)
			http.Error(w, fmt.Sprintf("upstream error: %v", err), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		// Copy response headers
		for k, vv := range resp.Header {
			for _, v := range vv {
				w.Header().Add(k, v)
			}
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.WriteHeader(resp.StatusCode)

		// Pretty-print JSON for readability
		var raw map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
			// If decode fails, stream raw body
			io.Copy(w, resp.Body)
			return
		}
		pretty, _ := json.MarshalIndent(raw, "", "  ")
		w.Write(pretty)
	})

	addr := ":" + port
	log.Printf("Reddit JSON Proxy running on http://localhost%s", addr)
	log.Printf("Usage: http://localhost%s/r/<subreddit>/.json", addr)
	log.Printf("Usage: http://localhost%s/r/<subreddit>/hot/.json?limit=25", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
