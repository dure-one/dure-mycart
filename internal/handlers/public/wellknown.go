package handlers

import (
	"fmt"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

// getWebSocketURL constructs WebSocket URL from environment variables.
// Returns empty string if no domain is configured.
func getWebSocketURL() string {
	// Primary: MYCART_DOMAIN
	domain := os.Getenv("MYCART_DOMAIN")
	if domain == "" {
		// Fallback: XMPP_DOMAIN
		domain = os.Getenv("XMPP_DOMAIN")
	}
	if domain == "" {
		return ""
	}

	// Allow custom path override, default to /xmpp-websocket
	path := os.Getenv("XMPP_WEBSOCKET_PATH")
	if path == "" {
		path = "/xmpp-websocket"
	}

	return fmt.Sprintf("wss://%s%s", domain, path)
}

// getS2SWebSocketURL constructs XEP-0468 S2S WebSocket URL from environment variables.
// Returns empty string if no domain is configured.
func getS2SWebSocketURL() string {
	domain := os.Getenv("MYCART_DOMAIN")
	if domain == "" {
		domain = os.Getenv("XMPP_DOMAIN")
	}
	if domain == "" {
		return ""
	}

	path := os.Getenv("XMPP_S2S_WEBSOCKET_PATH")
	if path == "" {
		path = "/xmpp-s2s-websocket"
	}

	return fmt.Sprintf("wss://%s%s", domain, path)
}

// getBOSHURL constructs BOSH URL from environment variables.
// Returns empty string if no domain is configured.
func getBOSHURL() string {
	domain := os.Getenv("MYCART_DOMAIN")
	if domain == "" {
		domain = os.Getenv("XMPP_DOMAIN")
	}
	if domain == "" {
		return ""
	}

	path := os.Getenv("XMPP_BOSH_PATH")
	if path == "" {
		path = "/http-bind"
	}

	return fmt.Sprintf("https://%s%s", domain, path)
}

// getS2SBoshURL constructs S2S BOSH URL from environment variables.
// Returns empty string if no domain is configured.
func getS2SBoshURL() string {
	domain := os.Getenv("MYCART_DOMAIN")
	if domain == "" {
		domain = os.Getenv("XMPP_DOMAIN")
	}
	if domain == "" {
		return ""
	}

	path := os.Getenv("XMPP_S2S_BOSH_PATH")
	if path == "" {
		path = "/s2s-bosh"
	}

	return fmt.Sprintf("https://%s%s", domain, path)
}

// getEnvPort reads an integer port from an environment variable, returning def on missing or invalid value.
func getEnvPort(envVar string, def int) int {
	s := os.Getenv(envVar)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 65535 {
		return def
	}
	return n
}

// HostMetaXML serves XEP-0156 host-meta in XML format
//
// @Summary      XMPP WebSocket discovery (XML)
// @Description  Serves XEP-0156 host-meta for XMPP WebSocket endpoint discovery
// @Tags         Well-Known
// @Produce      application/xrd+xml
// @Success      200 {string} string "XRD XML"
// @Router       /.well-known/host-meta [get]
func HostMetaXML(c fiber.Ctx) error {
	c.Set("Content-Type", "application/xrd+xml; charset=utf-8")
	c.Set("Access-Control-Allow-Origin", "*")

	wsURL := getWebSocketURL()
	boshURL := getBOSHURL()
	s2sWsURL := getS2SWebSocketURL()
	s2sBoshURL := getS2SBoshURL()

	xrd := "<?xml version='1.0' encoding='utf-8'?>\n<XRD xmlns='http://docs.oasis-open.org/ns/xri/xrd-1.0'>\n"
	if wsURL != "" {
		xrd += fmt.Sprintf("  <Link rel=\"urn:xmpp:alt-connections:websocket\" href=\"%s\" />\n", wsURL)
	}
	if boshURL != "" {
		xrd += fmt.Sprintf("  <Link rel=\"urn:xmpp:alt-connections:xbosh\" href=\"%s\" />\n", boshURL)
	}
	if s2sWsURL != "" {
		xrd += fmt.Sprintf("  <Link rel=\"urn:xmpp:alt-connections:s2s-websocket\" href=\"%s\" />\n", s2sWsURL)
	}
	if s2sBoshURL != "" {
		xrd += fmt.Sprintf("  <Link rel=\"urn:xmpp:alt-connections:s2s-xbosh\" href=\"%s\" />\n", s2sBoshURL)
	}
	xrd += "</XRD>"

	return c.SendString(xrd)
}

// HostMetaJSON serves XEP-0156 host-meta in JSON format
//
// @Summary      XMPP WebSocket discovery (JSON)
// @Description  Serves XEP-0156 host-meta for XMPP WebSocket endpoint discovery
// @Tags         Well-Known
// @Produce      application/jrd+json
// @Success      200 {object} map[string]any "JRD JSON"
// @Router       /.well-known/host-meta.json [get]
func HostMetaJSON(c fiber.Ctx) error {
	c.Set("Content-Type", "application/jrd+json; charset=utf-8")
	c.Set("Access-Control-Allow-Origin", "*")

	wsURL := getWebSocketURL()
	boshURL := getBOSHURL()
	s2sWsURL := getS2SWebSocketURL()
	s2sBoshURL := getS2SBoshURL()

	domain := os.Getenv("MYCART_DOMAIN")
	if domain == "" {
		domain = os.Getenv("XMPP_DOMAIN")
	}

	links := []map[string]any{}
	if wsURL != "" {
		links = append(links, map[string]any{"rel": "urn:xmpp:alt-connections:websocket", "href": wsURL})
	}
	if boshURL != "" {
		links = append(links, map[string]any{"rel": "urn:xmpp:alt-connections:xbosh", "href": boshURL})
	}
	if s2sWsURL != "" {
		links = append(links, map[string]any{"rel": "urn:xmpp:alt-connections:s2s-websocket", "href": s2sWsURL})
	}
	if s2sBoshURL != "" {
		links = append(links, map[string]any{"rel": "urn:xmpp:alt-connections:s2s-xbosh", "href": s2sBoshURL})
	}
	if domain != "" {
		links = append(links,
			map[string]any{"rel": "urn:xmpp:alt-connections:tls", "port": getEnvPort("XMPP_C2S_TLS_PORT", 5222)},
			map[string]any{"rel": "urn:xmpp:alt-connections:quic", "port": getEnvPort("XMPP_C2S_QUIC_PORT", 443)},
			map[string]any{"rel": "urn:xmpp:alt-connections:s2s-tls", "port": getEnvPort("XMPP_S2S_TLS_PORT", 5269)},
			map[string]any{"rel": "urn:xmpp:alt-connections:s2s-quic", "port": getEnvPort("XMPP_S2S_QUIC_PORT", 443)},
		)
	}

	return c.JSON(map[string]any{
		"xmpp":  map[string]any{"ttl": getEnvPort("XMPP_HOST_META_TTL", 3600)},
		"links": links,
	})
}
