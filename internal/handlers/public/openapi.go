package handlers

import (
	"encoding/json"
	"sync"

	"github.com/gofiber/fiber/v3"

	swaggerdocs "github.com/dure-one/dure-mycart/docs/swagger"
	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/internal/queries"
	"github.com/dure-one/dure-mycart/internal/seo"
)

var (
	specOnce sync.Once
	specData []byte
)

// patchedSpec returns the embedded swagger.json with host and schemes set from the request.
func patchedSpec(c fiber.Ctx) ([]byte, error) {
	specOnce.Do(func() {
		specData, _ = swaggerdocs.FS.ReadFile("swagger.json")
	})
	if len(specData) == 0 {
		return nil, nil
	}
	// Patch host and schemes per-request so Swagger UI builds correct URLs.
	// swagger.json has a hardcoded host/no schemes; override with the
	// actual request host and protocol to prevent "URL scheme must be
	// http or https" errors in the browser.
	var spec map[string]any
	if err := json.Unmarshal(specData, &spec); err != nil {
		return nil, err
	}
	spec["host"] = c.Host()
	spec["schemes"] = []string{c.Scheme()}
	return json.Marshal(spec)
}

// OpenAPISpec serves the filtered OpenAPI spec for public API consumers.
// Respects OpenAPIEnabled and include/exclude route rules from SEO settings.
func OpenAPISpec(c fiber.Ctx) error {
	db := queries.DB()
	s, err := queries.GetSettingByGroup[models.SEO](c.Context(), db)
	if err != nil || !s.OpenAPIEnabled {
		return c.SendStatus(fiber.StatusNotFound)
	}

	patched, err := patchedSpec(c)
	if err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}
	if patched == nil {
		return c.SendStatus(fiber.StatusNotFound)
	}

	m := seo.NewMatcher(s.OpenAPIInclude, s.OpenAPIExclude)
	filtered, err := seo.FilterSpec(patched, m)
	if err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	c.Set(fiber.HeaderContentType, "application/json")
	return c.Send(filtered)
}

// OpenAPISpecFull serves the full unfiltered OpenAPI spec for the admin Swagger UI.
// No OpenAPIEnabled check, no route filter — always returns all routes.
func OpenAPISpecFull(c fiber.Ctx) error {
	patched, err := patchedSpec(c)
	if err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}
	if patched == nil {
		return c.SendStatus(fiber.StatusNotFound)
	}
	c.Set(fiber.HeaderContentType, "application/json")
	return c.Send(patched)
}
