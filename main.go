package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"go-reports/internal/examples"
	"go-reports/internal/render"
	"go-reports/internal/report"
	"go-reports/internal/usecase"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("POST /v1/reports/render", handleRenderReport)

	mux.HandleFunc("GET /report/sample/{path...}", handleSampleReport)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8088"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           loggingMiddleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("go-reports server started on :%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start))
	})
}

func handleRenderReport(w http.ResponseWriter, r *http.Request) {
	var payload report.RenderPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid json payload", http.StatusBadRequest)
		return
	}

	if err := usecase.ValidatePayload(payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rendered, err := render.Render(payload)
	if err != nil {
		http.Error(w, "failed to render report", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", rendered.MimeType)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+payload.ReportType+"."+rendered.Ext+"\"")
	_, _ = w.Write(rendered.Content)
}

func handleSampleReport(w http.ResponseWriter, r *http.Request) {
	path := r.PathValue("path")
	parts := strings.Split(path, ".")
	if len(parts) != 2 {
		http.Error(w, "expected /report/sample/{type}.{format}", http.StatusBadRequest)
		return
	}

	reportType := parts[0]
	format := strings.ToLower(parts[1])
	payload, err := examples.BuildPayload(reportType, format)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rendered, err := render.Render(payload)
	if err != nil {
		http.Error(w, "failed to render sample report", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", rendered.MimeType)
	w.Header().Set("Content-Disposition", "attachment; filename=\"sample-"+reportType+"."+rendered.Ext+"\"")
	_, _ = w.Write(rendered.Content)
}
