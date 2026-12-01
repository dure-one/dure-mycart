package handlers

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/dure-one/dure-mycart/internal/testutil"
)

func TestGetS2SWebSocketURL(t *testing.T) {
	tests := []struct {
		name         string
		mycartDomain string
		xmppDomain   string
		s2sPath      string
		wantURL      string
	}{
		{
			name:         "uses MYCART_DOMAIN with default path",
			mycartDomain: "example.com",
			wantURL:      "wss://example.com/xmpp-s2s-websocket",
		},
		{
			name:       "falls back to XMPP_DOMAIN",
			xmppDomain: "xmpp.example.com",
			wantURL:    "wss://xmpp.example.com/xmpp-s2s-websocket",
		},
		{
			name:         "uses custom XMPP_S2S_WEBSOCKET_PATH",
			mycartDomain: "example.com",
			s2sPath:      "/s2s-ws",
			wantURL:      "wss://example.com/s2s-ws",
		},
		{
			name:    "returns empty when no domain configured",
			wantURL: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mycartDomain != "" {
				t.Setenv("MYCART_DOMAIN", tt.mycartDomain)
			}
			if tt.xmppDomain != "" {
				t.Setenv("XMPP_DOMAIN", tt.xmppDomain)
			}
			if tt.s2sPath != "" {
				t.Setenv("XMPP_S2S_WEBSOCKET_PATH", tt.s2sPath)
			}
			url := getS2SWebSocketURL()
			if url != tt.wantURL {
				t.Errorf("getS2SWebSocketURL() = %q, want %q", url, tt.wantURL)
			}
		})
	}
}

func TestGetBOSHURL(t *testing.T) {
	tests := []struct {
		name         string
		mycartDomain string
		xmppDomain   string
		boshPath     string
		wantURL      string
	}{
		{
			name:         "uses MYCART_DOMAIN with default path",
			mycartDomain: "example.com",
			wantURL:      "https://example.com/http-bind",
		},
		{
			name:       "falls back to XMPP_DOMAIN",
			xmppDomain: "xmpp.example.com",
			wantURL:    "https://xmpp.example.com/http-bind",
		},
		{
			name:         "MYCART_DOMAIN takes precedence over XMPP_DOMAIN",
			mycartDomain: "mycart.example.com",
			xmppDomain:   "xmpp.example.com",
			wantURL:      "https://mycart.example.com/http-bind",
		},
		{
			name:         "uses custom XMPP_BOSH_PATH",
			mycartDomain: "example.com",
			boshPath:     "/bosh",
			wantURL:      "https://example.com/bosh",
		},
		{
			name:    "returns empty when no domain configured",
			wantURL: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mycartDomain != "" {
				t.Setenv("MYCART_DOMAIN", tt.mycartDomain)
			}
			if tt.xmppDomain != "" {
				t.Setenv("XMPP_DOMAIN", tt.xmppDomain)
			}
			if tt.boshPath != "" {
				t.Setenv("XMPP_BOSH_PATH", tt.boshPath)
			}
			url := getBOSHURL()
			if url != tt.wantURL {
				t.Errorf("getBOSHURL() = %q, want %q", url, tt.wantURL)
			}
		})
	}
}

func TestGetWebSocketURL(t *testing.T) {
	tests := []struct {
		name           string
		mycartDomain   string
		xmppDomain     string
		websocketPath  string
		wantURL        string
	}{
		{
			name:         "uses MYCART_DOMAIN with default path",
			mycartDomain: "example.com",
			wantURL:      "wss://example.com/xmpp-websocket",
		},
		{
			name:       "falls back to XMPP_DOMAIN",
			xmppDomain: "xmpp.example.com",
			wantURL:    "wss://xmpp.example.com/xmpp-websocket",
		},
		{
			name:          "MYCART_DOMAIN takes precedence over XMPP_DOMAIN",
			mycartDomain:  "mycart.example.com",
			xmppDomain:    "xmpp.example.com",
			wantURL:       "wss://mycart.example.com/xmpp-websocket",
		},
		{
			name:          "uses custom XMPP_WEBSOCKET_PATH",
			mycartDomain:  "example.com",
			websocketPath: "/ws",
			wantURL:       "wss://example.com/ws",
		},
		{
			name:    "returns empty when no domain configured",
			wantURL: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mycartDomain != "" {
				t.Setenv("MYCART_DOMAIN", tt.mycartDomain)
			}
			if tt.xmppDomain != "" {
				t.Setenv("XMPP_DOMAIN", tt.xmppDomain)
			}
			if tt.websocketPath != "" {
				t.Setenv("XMPP_WEBSOCKET_PATH", tt.websocketPath)
			}
			url := getWebSocketURL()
			if url != tt.wantURL {
				t.Errorf("getWebSocketURL() = %q, want %q", url, tt.wantURL)
			}
		})
	}
}

func TestGetS2SBoshURL(t *testing.T) {
	tests := []struct {
		name         string
		mycartDomain string
		xmppDomain   string
		s2sBoshPath  string
		wantURL      string
	}{
		{
			name:         "uses MYCART_DOMAIN with default path",
			mycartDomain: "example.com",
			wantURL:      "https://example.com/s2s-bosh",
		},
		{
			name:       "falls back to XMPP_DOMAIN",
			xmppDomain: "xmpp.example.com",
			wantURL:    "https://xmpp.example.com/s2s-bosh",
		},
		{
			name:         "uses custom XMPP_S2S_BOSH_PATH",
			mycartDomain: "example.com",
			s2sBoshPath:  "/custom-s2s-bosh",
			wantURL:      "https://example.com/custom-s2s-bosh",
		},
		{
			name:    "returns empty when no domain configured",
			wantURL: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mycartDomain != "" {
				t.Setenv("MYCART_DOMAIN", tt.mycartDomain)
			}
			if tt.xmppDomain != "" {
				t.Setenv("XMPP_DOMAIN", tt.xmppDomain)
			}
			if tt.s2sBoshPath != "" {
				t.Setenv("XMPP_S2S_BOSH_PATH", tt.s2sBoshPath)
			}
			url := getS2SBoshURL()
			if url != tt.wantURL {
				t.Errorf("getS2SBoshURL() = %q, want %q", url, tt.wantURL)
			}
		})
	}
}

func TestHostMetaXML(t *testing.T) {
	app, _, cleanup := testutil.SetupTestApp(t)
	defer cleanup()

	app.Get("/.well-known/host-meta", HostMetaXML)

	tests := []struct {
		name         string
		mycartDomain string
		websocketPath string
		wantStatus   int
		wantContains []string
		wantNotContain string
	}{
		{
			name:       "returns empty XRD when no domain configured",
			wantStatus: http.StatusOK,
			wantContains: []string{
				"<?xml version='1.0' encoding='utf-8'?>",
				"<XRD xmlns='http://docs.oasis-open.org/ns/xri/xrd-1.0'>",
			},
			wantNotContain: "urn:xmpp:alt-connections:websocket",
		},
		{
			name:         "includes WebSocket link when domain configured",
			mycartDomain: "example.com",
			wantStatus:   http.StatusOK,
			wantContains: []string{
				"<?xml version='1.0' encoding='utf-8'?>",
				"<XRD xmlns='http://docs.oasis-open.org/ns/xri/xrd-1.0'>",
				`<Link rel="urn:xmpp:alt-connections:websocket"`,
				`href="wss://example.com/xmpp-websocket"`,
			},
		},
		{
			name:          "uses custom WebSocket path",
			mycartDomain:  "test.example.com",
			websocketPath: "/ws",
			wantStatus:    http.StatusOK,
			wantContains: []string{
				`href="wss://test.example.com/ws"`,
			},
		},
		{
			name:         "includes BOSH link when domain configured",
			mycartDomain: "example.com",
			wantStatus:   http.StatusOK,
			wantContains: []string{
				`<Link rel="urn:xmpp:alt-connections:xbosh"`,
				`href="https://example.com/http-bind"`,
			},
		},
		{
			name:       "returns empty XRD without BOSH when no domain",
			wantStatus: http.StatusOK,
			wantNotContain: "urn:xmpp:alt-connections:xbosh",
		},
		{
			name:         "includes S2S WebSocket link when domain configured",
			mycartDomain: "example.com",
			wantStatus:   http.StatusOK,
			wantContains: []string{
				`<Link rel="urn:xmpp:alt-connections:s2s-websocket"`,
				`href="wss://example.com/xmpp-s2s-websocket"`,
			},
		},
		{
			name:         "includes S2S BOSH link when domain configured",
			mycartDomain: "example.com",
			wantStatus:   http.StatusOK,
			wantContains: []string{
				`<Link rel="urn:xmpp:alt-connections:s2s-xbosh"`,
				`href="https://example.com/s2s-bosh"`,
			},
		},
		{
			name:           "does not include S2S BOSH link when no domain",
			wantStatus:     http.StatusOK,
			wantNotContain: "urn:xmpp:alt-connections:s2s-xbosh",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mycartDomain != "" {
				t.Setenv("MYCART_DOMAIN", tt.mycartDomain)
			}
			if tt.websocketPath != "" {
				t.Setenv("XMPP_WEBSOCKET_PATH", tt.websocketPath)
			}

			resp := testutil.DoRequest(t, app, http.MethodGet, "/.well-known/host-meta", "", "")
			defer func() { _ = resp.Body.Close() }()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}

			contentType := resp.Header.Get("Content-Type")
			if !strings.Contains(contentType, "application/xrd+xml") {
				t.Errorf("Content-Type = %s, want application/xrd+xml", contentType)
			}

			cors := resp.Header.Get("Access-Control-Allow-Origin")
			if cors != "*" {
				t.Errorf("Access-Control-Allow-Origin = %s, want *", cors)
			}

			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("Failed to read response body: %v", err)
			}
			body := string(bodyBytes)
			for _, want := range tt.wantContains {
				if !strings.Contains(body, want) {
					t.Errorf("Response missing %q, got: %s", want, body)
				}
			}
			if tt.wantNotContain != "" && strings.Contains(body, tt.wantNotContain) {
				t.Errorf("Response should not contain %q, got: %s", tt.wantNotContain, body)
			}
		})
	}
}

func TestHostMetaJSON(t *testing.T) {
	app, _, cleanup := testutil.SetupTestApp(t)
	defer cleanup()

	app.Get("/.well-known/host-meta.json", HostMetaJSON)

	tests := []struct {
		name         string
		mycartDomain string
		websocketPath string
		wantStatus   int
		wantContains []string
	}{
		{
			name:       "returns empty links when no domain configured",
			wantStatus: http.StatusOK,
			wantContains: []string{
				`"links":[]`,
			},
		},
		{
			name:         "includes WebSocket link when domain configured",
			mycartDomain: "example.com",
			wantStatus:   http.StatusOK,
			wantContains: []string{
				`"rel":"urn:xmpp:alt-connections:websocket"`,
				`"href":"wss://example.com/xmpp-websocket"`,
			},
		},
		{
			name:          "uses custom WebSocket path",
			mycartDomain:  "test.example.com",
			websocketPath: "/ws",
			wantStatus:    http.StatusOK,
			wantContains: []string{
				`"href":"wss://test.example.com/ws"`,
			},
		},
		{
			name:         "includes BOSH link when domain configured",
			mycartDomain: "example.com",
			wantStatus:   http.StatusOK,
			wantContains: []string{
				`"rel":"urn:xmpp:alt-connections:xbosh"`,
				`"href":"https://example.com/http-bind"`,
			},
		},
		{
			name:         "includes S2S WebSocket link when domain configured",
			mycartDomain: "example.com",
			wantStatus:   http.StatusOK,
			wantContains: []string{
				`"rel":"urn:xmpp:alt-connections:s2s-websocket"`,
				`"href":"wss://example.com/xmpp-s2s-websocket"`,
			},
		},
		{
			name:         "includes S2S BOSH link when domain configured",
			mycartDomain: "example.com",
			wantStatus:   http.StatusOK,
			wantContains: []string{
				`"rel":"urn:xmpp:alt-connections:s2s-xbosh"`,
				`"href":"https://example.com/s2s-bosh"`,
			},
		},
		{
			name:         "includes XEP-0487 xmpp.ttl in response",
			mycartDomain: "example.com",
			wantStatus:   http.StatusOK,
			wantContains: []string{`"ttl":`, `"xmpp":{`},
		},
		{
			name:         "includes port-based links when domain configured",
			mycartDomain: "example.com",
			wantStatus:   http.StatusOK,
			wantContains: []string{
				`"rel":"urn:xmpp:alt-connections:tls"`,
				`"port":5222`,
				`"rel":"urn:xmpp:alt-connections:s2s-tls"`,
				`"port":5269`,
				`"rel":"urn:xmpp:alt-connections:s2s-quic"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mycartDomain != "" {
				t.Setenv("MYCART_DOMAIN", tt.mycartDomain)
			}
			if tt.websocketPath != "" {
				t.Setenv("XMPP_WEBSOCKET_PATH", tt.websocketPath)
			}

			resp := testutil.DoRequest(t, app, http.MethodGet, "/.well-known/host-meta.json", "", "")
			defer func() { _ = resp.Body.Close() }()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}

			contentType := resp.Header.Get("Content-Type")
			if !strings.Contains(contentType, "application/jrd+json") && !strings.Contains(contentType, "application/json") {
				t.Errorf("Content-Type = %s, want application/jrd+json or application/json", contentType)
			}

			cors := resp.Header.Get("Access-Control-Allow-Origin")
			if cors != "*" {
				t.Errorf("Access-Control-Allow-Origin = %s, want *", cors)
			}

			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("Failed to read response body: %v", err)
			}
			body := string(bodyBytes)
			for _, want := range tt.wantContains {
				if !strings.Contains(body, want) {
					t.Errorf("Response missing %q, got: %s", want, body)
				}
			}
		})
	}
}
