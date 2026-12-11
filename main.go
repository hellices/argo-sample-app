package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

var version = "dev"

func main() {
	color := os.Getenv("COLOR")
	if color == "" {
		color = "#2563eb"
	}
	host, _ := os.Hostname()
	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") })
	http.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<html><body style="font-family:sans-serif;background:%s;color:white;text-align:center;padding-top:15vh">
<h1>argo-sample-app</h1><h2>version: %s</h2><p>pod: %s</p></body></html>`, color, version, host)
	})
	log.Printf("argo-sample-app %s listening on :8080", version)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
