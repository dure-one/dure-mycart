package app

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestHealthServerHealthy(t *testing.T) {
	t.Parallel()

	state := &HealthState{}
	addr := freeHealthAddr(t)
	go StartHealthServer(addr, state)
	waitHealthServer(t, addr)

	resp, err := http.Get("http://" + addr + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), `"ok"`) {
		t.Fatalf("body %q does not contain \"ok\"", body)
	}
}

func TestHealthServerACMEError(t *testing.T) {
	t.Parallel()

	state := &HealthState{}
	addr := freeHealthAddr(t)
	go StartHealthServer(addr, state)
	waitHealthServer(t, addr)

	state.SetACMEError(fmt.Errorf("urn:ietf:params:acme:error:rateLimited: too many certificates"))

	resp, err := http.Get("http://" + addr + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "acme_error") {
		t.Fatalf("body %q does not contain \"acme_error\"", body)
	}
}

func TestHealthServerClearError(t *testing.T) {
	t.Parallel()

	state := &HealthState{}
	addr := freeHealthAddr(t)
	go StartHealthServer(addr, state)
	waitHealthServer(t, addr)

	state.SetACMEError(fmt.Errorf("rateLimited"))
	state.ClearACMEError()

	resp, err := http.Get("http://" + addr + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
}

func freeHealthAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("freeHealthAddr: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()
	return addr
}

func waitHealthServer(t *testing.T, addr string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get("http://" + addr + "/health")
		if err == nil {
			resp.Body.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("health server at %s did not start in time", addr)
}
