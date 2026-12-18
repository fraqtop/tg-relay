package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"
)

func main() {
	target, _ := url.Parse("https://api.telegram.org")
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = &http.Transport{
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
	}

	origDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		origDirector(req)
		req.Host = target.Host
		req.Header.Del("X-Relay-Secret")
	}

	secret := os.Getenv("RELAY_SECRET")

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		client := &http.Client{Timeout: 8 * time.Second}
		resp, err := client.Get("https://api.telegram.org")
		if err != nil {
			http.Error(w, fmt.Sprintf("telegram unreachable: %v", err), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, resp.Body)
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "ok (telegram status: %d)", resp.StatusCode)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if secret != "" && r.Header.Get("X-Relay-Secret") != secret {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		proxy.ServeHTTP(w, r)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	_ = http.ListenAndServe(":"+port, nil)
}
