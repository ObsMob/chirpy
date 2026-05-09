package main

import (
	"net/http"
	"log"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func main() {
	const port = "8080"
	const rootDir = "."
	cfg := apiConfig{}
	
	mux := http.NewServeMux()
	baseHandler := http.StripPrefix("/app", http.FileServer(http.Dir(rootDir)))
	mux.Handle("/app/", cfg.middlewareHandler(baseHandler))

	mux.HandleFunc("GET /api/healthz", healthHandler)
	mux.HandleFunc("POST /api/validate_chirp", validateHandler)

	mux.HandleFunc("GET /admin/metrics", cfg.hitsHandler)
	mux.HandleFunc("POST /admin/reset", cfg.resetHandler)
	
	server := &http.Server{
		Addr:		":"+port,
		Handler: 	mux,
	}
	log.Printf("| Serving from %s on port: %s\n", rootDir, port)
	log.Fatal(server.ListenAndServe())
}
