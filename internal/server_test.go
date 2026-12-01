package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/acme"
)

func TestServeCertWaitPage(t *testing.T) {
	t.Parallel()

	startTime := time.Now().Add(-30 * time.Second) // 30 seconds ago
	req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	w := httptest.NewRecorder()

	serveCertWaitPage(w, req, startTime)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusServiceUnavailable)
	}

	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}

	if refresh := resp.Header.Get("Refresh"); refresh != "5" {
		t.Errorf("Refresh = %q, want 5", refresh)
	}

	body := w.Body.String()
	want := []string{
		"Certificate Acquisition",
		"Let's Encrypt",
		"example.com",
		"30s", // Should show ~30 seconds elapsed
	}
	for _, s := range want {
		if !strings.Contains(body, s) {
			t.Errorf("response missing %q", s)
		}
	}
}

func TestGetACMEClient(t *testing.T) {
	tests := []struct {
		name        string
		provider    string
		staging     string
		directoryURL string
		wantURL     string
		wantErr     bool
	}{
		{
			name:    "default Let's Encrypt production",
			wantURL: "https://acme-v02.api.letsencrypt.org/directory",
		},
		{
			name:    "Let's Encrypt staging",
			staging: "true",
			wantURL: "https://acme-staging-v02.api.letsencrypt.org/directory",
		},
		{
			name:     "Google Trust Services production",
			provider: "google",
			wantURL:  "https://dv.acme-v02.api.pki.goog/directory",
		},
		{
			name:     "GTS alias production",
			provider: "gts",
			wantURL:  "https://dv.acme-v02.api.pki.goog/directory",
		},
		{
			name:     "Google Trust Services staging",
			provider: "google",
			staging:  "true",
			wantURL:  "https://dv.acme-v02.test-api.pki.goog/directory",
		},
		{
			name:     "ZeroSSL",
			provider: "zerossl",
			wantURL:  "https://acme.zerossl.com/v2/DV90",
		},
		{
			name:         "custom directory URL",
			directoryURL: "https://custom.acme.example.com/directory",
			wantURL:      "https://custom.acme.example.com/directory",
		},
		{
			name:     "unsupported provider",
			provider: "invalid",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.provider != "" {
				t.Setenv("ACME_PROVIDER", tt.provider)
			}
			if tt.staging != "" {
				t.Setenv("ACME_STAGING", tt.staging)
			}
			if tt.directoryURL != "" {
				t.Setenv("ACME_DIRECTORY_URL", tt.directoryURL)
			}

			client, err := getACMEClient()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if client.DirectoryURL != tt.wantURL {
				t.Errorf("DirectoryURL = %q, want %q", client.DirectoryURL, tt.wantURL)
			}
		})
	}
}

func TestGetEAB(t *testing.T) {
	tests := []struct {
		name     string
		provider string
		kid      string
		hmacKey  string
		wantNil  bool
		wantErr  bool
	}{
		{
			name:    "not required - Let's Encrypt",
			wantNil: true,
		},
		{
			name:     "not required - no provider",
			provider: "",
			wantNil:  true,
		},
		{
			name:     "GTS with valid keys",
			provider: "google",
			kid:      "test-kid-123",
			hmacKey:  "dGVzdC1obWFjLWtleQ", // valid base64url
		},
		{
			name:     "GTS missing KID",
			provider: "gts",
			hmacKey:  "dGVzdC1obWFjLWtleQ",
			wantErr:  true,
		},
		{
			name:     "GTS missing HMAC key",
			provider: "google",
			kid:      "test-kid-123",
			wantErr:  true,
		},
		{
			name:     "GTS invalid key format",
			provider: "google",
			kid:      "test-kid-123",
			hmacKey:  "invalid!@#$",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.provider != "" {
				t.Setenv("ACME_PROVIDER", tt.provider)
			}
			if tt.kid != "" {
				t.Setenv("GTS_EAB_KID", tt.kid)
			}
			if tt.hmacKey != "" {
				t.Setenv("GTS_EAB_HMAC_KEY", tt.hmacKey)
			}

			eab, err := getEAB()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantNil {
				if eab != nil {
					t.Errorf("expected nil EAB, got %+v", eab)
				}
				return
			}
			if eab == nil {
				t.Fatal("expected EAB, got nil")
			}
			if eab.KID != tt.kid {
				t.Errorf("KID = %q, want %q", eab.KID, tt.kid)
			}
		})
	}
}

func TestGetAllowedDomains(t *testing.T) {
	tests := []struct {
		name    string
		domain  string
		want    []string
	}{
		{
			name: "no MYCART_DOMAIN",
			want: []string{},
		},
		{
			name:   "single domain",
			domain: "example.com",
			want:   []string{"example.com", "xmpp.example.com"},
		},
		{
			name:   "subdomain",
			domain: "shop.example.com",
			want:   []string{"shop.example.com", "xmpp.shop.example.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.domain != "" {
				t.Setenv("MYCART_DOMAIN", tt.domain)
			} else {
				os.Unsetenv("MYCART_DOMAIN")
			}

			got := getAllowedDomains()
			if len(got) != len(tt.want) {
				t.Fatalf("got %d domains, want %d: %v", len(got), len(tt.want), got)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("domain[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestProbeACMEDirectory(t *testing.T) {
	t.Parallel()

	const validDir = `{"newNonce":"https://x/n","newAccount":"https://x/a","newOrder":"https://x/o","revokeCert":"https://x/r","keyChange":"https://x/k"}`

	t.Run("reachable directory succeeds", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(validDir))
		}))
		defer srv.Close()

		client := &acme.Client{DirectoryURL: srv.URL}
		if err := probeACMEDirectory(context.Background(), client); err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})

	t.Run("unreachable directory returns error", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		srv.Close() // close immediately so the port is unreachable

		client := &acme.Client{DirectoryURL: srv.URL}
		if err := probeACMEDirectory(context.Background(), client); err == nil {
			t.Error("expected error for unreachable directory, got nil")
		}
	})

	t.Run("non-JSON response returns error", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("internal error"))
		}))
		defer srv.Close()

		client := &acme.Client{DirectoryURL: srv.URL}
		if err := probeACMEDirectory(context.Background(), client); err == nil {
			t.Error("expected error for 500 response, got nil")
		}
	})
}
