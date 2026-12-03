package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v3"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/internal/queries"
	"github.com/dure-one/dure-mycart/internal/testutil"
)

// resetSpecOnce lets each sub-test start with a clean specOnce so that
// tests that run before the first enabled call do not poison later ones.
func resetSpecOnce() {
	specOnce = sync.Once{}
	specData = nil
}

func TestOpenAPISpec_DisabledReturns404(t *testing.T) {
	_, _, cleanup := testutil.SetupTestApp(t)
	defer cleanup()
	resetSpecOnce()

	app := fiber.New()
	app.Get("/swagger.json", OpenAPISpec)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/swagger.json", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404 when OpenAPI disabled", resp.StatusCode)
	}
}

func TestOpenAPISpec_EnabledReturnsJSON(t *testing.T) {
	_, _, cleanup := testutil.SetupTestApp(t)
	defer cleanup()
	resetSpecOnce()

	if err := queries.DB().UpdateSettingByGroup(t.Context(), &models.SEO{OpenAPIEnabled: true}); err != nil {
		t.Fatalf("enable OpenAPI: %v", err)
	}

	app := fiber.New()
	app.Get("/swagger.json", OpenAPISpec)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/swagger.json", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 when OpenAPI enabled", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	body, _ := io.ReadAll(resp.Body)
	var spec map[string]any
	if err := json.Unmarshal(body, &spec); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if spec["swagger"] == nil && spec["openapi"] == nil {
		t.Error("response JSON missing swagger/openapi version field")
	}
}

func TestOpenAPISpec_PatchesHostFromRequest(t *testing.T) {
	_, _, cleanup := testutil.SetupTestApp(t)
	defer cleanup()
	resetSpecOnce()

	if err := queries.DB().UpdateSettingByGroup(t.Context(), &models.SEO{OpenAPIEnabled: true}); err != nil {
		t.Fatalf("enable OpenAPI: %v", err)
	}

	app := fiber.New()
	app.Get("/swagger.json", OpenAPISpec)

	req := httptest.NewRequest(http.MethodGet, "/swagger.json", nil)
	req.Host = "myshop.example.com:9090"
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	var spec map[string]any
	if err := json.Unmarshal(body, &spec); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if spec["host"] != "myshop.example.com:9090" {
		t.Errorf("host = %q, want myshop.example.com:9090", spec["host"])
	}
}

func TestOpenAPISpecFull_AlwaysReturnsSpec(t *testing.T) {
	_, _, cleanup := testutil.SetupTestApp(t)
	defer cleanup()
	resetSpecOnce()

	// OpenAPIEnabled is false (default) — SpecFull must still return 200.
	app := fiber.New()
	app.Get("/_/swagger/api-spec.json", OpenAPISpecFull)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/_/swagger/api-spec.json", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 (OpenAPISpecFull must ignore OpenAPIEnabled)", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	var spec map[string]any
	if err := json.Unmarshal(body, &spec); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if spec["swagger"] == nil && spec["openapi"] == nil {
		t.Error("response missing swagger/openapi version field")
	}
}

func TestOpenAPISpec_PatchesSchemesFromRequest(t *testing.T) {
	_, _, cleanup := testutil.SetupTestApp(t)
	defer cleanup()
	resetSpecOnce()

	if err := queries.DB().UpdateSettingByGroup(t.Context(), &models.SEO{OpenAPIEnabled: true}); err != nil {
		t.Fatalf("enable OpenAPI: %v", err)
	}

	app := fiber.New()
	app.Get("/swagger.json", OpenAPISpec)

	req := httptest.NewRequest(http.MethodGet, "/swagger.json", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	var spec map[string]any
	if err := json.Unmarshal(body, &spec); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	schemes, ok := spec["schemes"].([]any)
	if !ok || len(schemes) == 0 {
		t.Fatalf("schemes missing or empty: %v", spec["schemes"])
	}
	scheme, _ := schemes[0].(string)
	if scheme != "http" && scheme != "https" {
		t.Errorf("schemes[0] = %q, want http or https", scheme)
	}
}
