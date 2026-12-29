package app

import (
	"encoding/json"
	"net/http"
)

// StartHealthServer starts a minimal HTTP server on addr serving GET /health.
// Returns 200 {"status":"ok"} while the process is running. The second argument
// is ignored and exists only for call-site compatibility.
func StartHealthServer(addr string, _ interface{}) {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	srv := &http.Server{Addr: addr, Handler: mux}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger().Error().Err(err).Msgf("health server on %s exited", addr)
	}
}
