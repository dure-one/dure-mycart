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

func OpenAPISpec(c fiber.Ctx) error {
	db := queries.DB()
	s, err := queries.GetSettingByGroup[models.SEO](c.Context(), db)
	if err != nil || !s.OpenAPIEnabled {
		return c.SendStatus(fiber.StatusNotFound)
	}

	specOnce.Do(func() {
		specData, _ = swaggerdocs.FS.ReadFile("swagger.json")
	})

	if len(specData) == 0 {
		return c.SendStatus(fiber.StatusNotFound)
	}

	// Patch host and schemes per-request so Swagger UI builds correct URLs.
	// swagger.json has a hardcoded host/no schemes; override with the
	// actual request host and protocol to prevent "URL scheme must be
	// http or https" errors in the browser.
	var spec map[string]any
	if err := json.Unmarshal(specData, &spec); err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}
	spec["host"] = c.Host()
	spec["schemes"] = []string{c.Scheme()}
	patched, err := json.Marshal(spec)
	if err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	m := seo.NewMatcher(s.OpenAPIInclude, s.OpenAPIExclude)
	filtered, err := seo.FilterSpec(patched, m)
	if err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	c.Set(fiber.HeaderContentType, "application/json")
	return c.Send(filtered)
}
