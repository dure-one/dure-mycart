package handlers

import (
	"fmt"
	"os"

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

	links := []map[string]string{}
	if wsURL != "" {
		links = append(links, map[string]string{
			"rel":  "urn:xmpp:alt-connections:websocket",
			"href": wsURL,
		})
	}
	if boshURL != "" {
		links = append(links, map[string]string{
			"rel":  "urn:xmpp:alt-connections:xbosh",
			"href": boshURL,
		})
	}
	if s2sWsURL != "" {
		links = append(links, map[string]string{
			"rel":  "urn:xmpp:alt-connections:s2s-websocket",
			"href": s2sWsURL,
		})
	}

	return c.JSON(map[string]any{"links": links})
}
