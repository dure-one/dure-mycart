package cloudflare

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchRanges_Live(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping: requires network access")
	}
	var warned []string
	ranges := FetchRanges(func(msg string) { warned = append(warned, msg) })
	if len(ranges) == 0 {
		t.Fatal("FetchRanges returned empty slice")
	}
	if len(warned) > 0 {
		t.Logf("warnings: %v", warned)
	}
}

func TestFetchRanges_ParsesMockResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"result": map[string]any{
				"ipv4_cidrs": []string{"1.2.3.0/24", "5.6.7.0/24"},
				"ipv6_cidrs": []string{"2606:4700::/32"},
			},
		})
	}))
	defer srv.Close()

	orig := http.DefaultTransport
	http.DefaultTransport = &mockTransport{base: orig, target: srv.URL}
	t.Cleanup(func() { http.DefaultTransport = orig })

	var warned []string
	ranges := FetchRanges(func(msg string) { warned = append(warned, msg) })
	if len(warned) > 0 {
		t.Fatalf("unexpected warnings: %v", warned)
	}
	if len(ranges) != 3 {
		t.Fatalf("got %d ranges, want 3: %v", len(ranges), ranges)
	}
}

func TestFetchRanges_FallbackOnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal error", http.StatusInternalServerError)
	}))
	defer srv.Close()

	orig := http.DefaultTransport
	http.DefaultTransport = &mockTransport{base: orig, target: srv.URL}
	t.Cleanup(func() { http.DefaultTransport = orig })

	var warned []string
	ranges := FetchRanges(func(msg string) { warned = append(warned, msg) })
	if len(warned) == 0 {
		t.Error("expected a warning on error response")
	}
	fb := Fallback()
	if len(ranges) != len(fb) {
		t.Errorf("expected fallback (%d), got %d ranges", len(fb), len(ranges))
	}
}

func TestFallback_IsNonEmpty(t *testing.T) {
	fb := Fallback()
	if len(fb) == 0 {
		t.Fatal("Fallback() must not be empty")
	}
}

// mockTransport redirects every request to target, using base for the actual roundtrip.
type mockTransport struct {
	base   http.RoundTripper
	target string // e.g. "http://127.0.0.1:PORT"
}

func (m *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r2 := req.Clone(req.Context())
	// Replace scheme+host, keep path+query.
	r2.URL.Scheme = "http"
	r2.URL.Host = m.target[len("http://"):]
	return m.base.RoundTrip(r2)
}
