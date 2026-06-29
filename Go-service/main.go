package main

import (
	"log"
	"net/http"
	"time"

	"student-report-service/internal/config"
	"student-report-service/internal/handler"
	"student-report-service/internal/nodeapi"
)

func main() {
	cfg := config.Load()

	client := nodeapi.New(cfg.NodeAPIBaseURL, cfg.NodeAPIUsername, cfg.NodeAPIPassword)
	reportHandler := handler.NewReportHandler(client)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/students/{id}/report", reportHandler.StudentReport)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           withRequestLogging(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Go report service listening on :%s (Node API: %s)", cfg.Port, cfg.NodeAPIBaseURL)
	log.Fatal(srv.ListenAndServe())
}

func withRequestLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start))
	})
}
