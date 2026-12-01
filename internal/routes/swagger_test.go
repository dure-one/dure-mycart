package routes

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	swaggerdocs "github.com/dure-one/dure-mycart/docs/swagger"
)

func TestSwaggerFS_ContainsRequiredFiles(t *testing.T) {
	required := []string{
		"index.html",
		"swagger-ui-bundle.js",
		"swagger-ui-standalone-preset.js",
		"swagger-ui.css",
		"swagger.json",
		"swagger-initializer.js",
	}
	for _, name := range required {
		if _, err := swaggerdocs.FS.Open(name); err != nil {
			t.Errorf("swaggerdocs.FS missing %q: %v", name, err)
		}
	}
}

func TestRegisterSwagger_ServesUIAtSwaggerPath(t *testing.T) {
	app := fiber.New()
	if err := RegisterSwagger(app); err != nil {
		t.Fatalf("RegisterSwagger: %v", err)
	}

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/_/swagger/", nil))
	if err != nil {
		t.Fatalf("GET /_/swagger/: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}
}

func TestRegisterSwagger_ServesBundle(t *testing.T) {
	app := fiber.New()
	if err := RegisterSwagger(app); err != nil {
		t.Fatalf("RegisterSwagger: %v", err)
	}

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/_/swagger/swagger-ui-bundle.js", nil))
	if err != nil {
		t.Fatalf("GET /_/swagger/swagger-ui-bundle.js: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
}

// TestRegisterSwagger_NotInterceptedByAdminSPA verifies that /_/swagger/ is
// served by the swagger handler and not swallowed by the AdminRoutes SPA
// catch-all, which is the production failure mode.
func TestRegisterSwagger_NotInterceptedByAdminSPA(t *testing.T) {
	app := fiber.New()
	if err := RegisterSwagger(app); err != nil {
		t.Fatalf("RegisterSwagger: %v", err)
	}
	AdminRoutes(app)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/_/swagger/", nil))
	if err != nil {
		t.Fatalf("GET /_/swagger/: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	// SvelteKit HTML has "__sveltekit_" in the script block; swagger UI does not.
	if strings.Contains(string(body), "__sveltekit_") {
		t.Error("/_/swagger/ returned SvelteKit SPA HTML — swagger handler not reached before admin SPA catch-all")
	}
	if !strings.Contains(string(body), "swagger-ui") {
		t.Error("/_/swagger/ response does not contain swagger-ui content")
	}
}
