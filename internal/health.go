package app

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
)

// HealthState tracks runtime health signals (e.g. ACME cert errors).
// Use a pointer receiver so the zero value is ready to use.
type HealthState struct {
	acmeErr atomic.Pointer[string]
}

// SetACMEError records an ACME error; health server will return 503 until cleared.
func (h *HealthState) SetACMEError(err error) {
	msg := err.Error()
	h.acmeErr.Store(&msg)
}

// ClearACMEError marks ACME as healthy again (e.g. after successful cert issue).
func (h *HealthState) ClearACMEError() {
	h.acmeErr.Store(nil)
}

// defaultHealth is the process-wide health state used in production.
var defaultHealth HealthState

// SetACMEError records an ACME error on the default health state.
func SetACMEError(err error) { defaultHealth.SetACMEError(err) }

// ClearACMEError clears the ACME error on the default health state.
func ClearACMEError() { defaultHealth.ClearACMEError() }

// StartHealthServer starts a minimal HTTP server on addr serving GET /health.
// Returns 200 {"status":"ok"} when healthy, 503 {"status":"acme_error","detail":"..."}
// when an ACME error is set. Runs until the process exits.
func StartHealthServer(addr string, state *HealthState) {
	if state == nil {
		state = &defaultHealth
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if p := state.acmeErr.Load(); p != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"status": "acme_error",
				"detail": *p,
			})
			return
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	srv := &http.Server{Addr: addr, Handler: mux}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger().Error().Err(err).Msgf("health server on %s exited", addr)
	}
}
