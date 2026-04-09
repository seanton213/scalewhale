package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"
)

var (
	requestsTotal int64
	inFlight      int64
	workTotal     int64
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /readyz", readyz)
	mux.HandleFunc("GET /metrics", metrics)
	mux.HandleFunc("POST /work", workHandler(logger))

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("scalewhale ready", "port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("listen error", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	logger.Info("signal received, shutting down", "signal", sig)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("shutdown error", "err", err)
	}
	logger.Info("bye")
}

func healthz(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "ok")
}

func readyz(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "ready")
}

// metrics returns a minimal Prometheus exposition format response.
// No external library needed — demonstrates understanding of the format.
func metrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprintf(w, "# HELP scalewhale_requests_total Total HTTP requests received.\n")
	fmt.Fprintf(w, "# TYPE scalewhale_requests_total counter\n")
	fmt.Fprintf(w, "scalewhale_requests_total %d\n\n", atomic.LoadInt64(&requestsTotal))
	fmt.Fprintf(w, "# HELP scalewhale_requests_in_flight Current in-flight /work requests.\n")
	fmt.Fprintf(w, "# TYPE scalewhale_requests_in_flight gauge\n")
	fmt.Fprintf(w, "scalewhale_requests_in_flight %d\n\n", atomic.LoadInt64(&inFlight))
	fmt.Fprintf(w, "# HELP scalewhale_work_total Total /work requests completed.\n")
	fmt.Fprintf(w, "# TYPE scalewhale_work_total counter\n")
	fmt.Fprintf(w, "scalewhale_work_total %d\n", atomic.LoadInt64(&workTotal))
}

// workHandler burns CPU for the requested duration (default 500ms) to produce
// a measurable load spike that triggers the HorizontalPodAutoscaler.
func workHandler(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&requestsTotal, 1)
		atomic.AddInt64(&inFlight, 1)
		defer atomic.AddInt64(&inFlight, -1)

		ms := 500
		if v := r.URL.Query().Get("ms"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 10_000 {
				ms = n
			}
		}

		start := time.Now()
		deadline := start.Add(time.Duration(ms) * time.Millisecond)
		iterations := 0
		for time.Now().Before(deadline) {
			_ = fib(35)
			iterations++
		}

		atomic.AddInt64(&workTotal, 1)
		elapsed := time.Since(start).Milliseconds()
		logger.Info("work done", "elapsed_ms", elapsed, "iterations", iterations)

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"elapsed_ms":%d,"iterations":%d}`, elapsed, iterations)
	}
}

func fib(n int) int {
	a, b := 0, 1
	for range n {
		a, b = b, a+b
	}
	return a
}
