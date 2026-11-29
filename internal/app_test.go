package app

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/dure-one/dure-mycart/internal/database"
	"github.com/dure-one/dure-mycart/internal/queries"
	"github.com/dure-one/dure-mycart/migrations"
	"github.com/dure-one/dure-mycart/pkg/logging"
)

func TestDetermineSchemaAndAddr(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		httpAddr     string
		httpsAddr    string
		wantSchema   string
		wantMainAddr string
	}{
		{"https wins", ":80", ":443", "https", ":443"},
		{"http fallback", ":80", "", "http", ":80"},
		{"empty http", "", "", "http", ""},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			schema, addr := determineSchemaAndAddr(tt.httpAddr, tt.httpsAddr)
			if schema != tt.wantSchema || addr != tt.wantMainAddr {
				t.Errorf("got (%s,%s), want (%s,%s)",
					schema, addr, tt.wantSchema, tt.wantMainAddr)
			}
		})
	}
}

func TestExtractHostOnly(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, want string
	}{
		{"example.com", "example.com"},
		{"example.com:443", "example.com"},
		{":443", ""},
		{"[::1]:443", "::1"},
		{"invalid:port:thing", "invalid:port:thing"},
	}
	for _, tc := range tests {
		if got := extractHostOnly(tc.in); got != tc.want {
			t.Errorf("extractHostOnly(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestIsInstallPath(t *testing.T) {
	t.Parallel()
	tests := []struct {
		path string
		want bool
	}{
		{"/_/install", true},
		{"/_/install/step1", true},
		{"/_/assets/logo.png", true},
		{"/_/_app/chunk.js", true},
		{"/_app/chunk.js", true},
		{"/api/install", true},
		{"/api/install/status", true},
		{"/api/settings", true},
		{"/api/products", true},
		{"/api/_/version", false},
		{"/api/sign/in", false},
		{"/uploads/1.png", true},
		{"/", false},
		{"/random", false},
		{"/_/", false},
	}
	for _, tc := range tests {
		if got := isInstallPath(tc.path); got != tc.want {
			t.Errorf("isInstallPath(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestSetupFiberApp_BuildsAppWithLimits(t *testing.T) {
	// log is a package-level pointer referenced by middleware.Fiber.
	setLogger(logging.New())

	app, err := setupFiberApp(false)
	if err != nil {
		t.Fatalf("setupFiberApp: %v", err)
	}
	if app == nil {
		t.Fatal("nil app returned")
	}
	t.Cleanup(func() { _ = app.Shutdown() })
}

func TestInstallCheck_RedirectsWhenNotInstalled(t *testing.T) {
	// Build a fresh DB in a temp CWD so the global queries.DB() is populated
	// with an uninitialised (installed='') row.
	prev, _ := os.Getwd()
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	_ = os.MkdirAll("lc_base", 0o775)
	t.Cleanup(func() { _ = os.Chdir(prev) })
	if err := queries.New(database.Config{Driver: database.DriverSQLite, DSN: database.DefaultSQLiteDSN}, migrations.Embed()); err != nil {
		t.Fatalf("queries.New: %v", err)
	}

	app := fiber.New()
	app.Get("/dashboard", InstallCheck, func(c fiber.Ctx) error { return c.SendStatus(http.StatusOK) })
	app.Get("/_/install", InstallCheck, func(c fiber.Ctx) error { return c.SendStatus(http.StatusOK) })

	// An unrelated URL should be redirected to /_/install.
	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != http.StatusSeeOther && resp.StatusCode != http.StatusFound {
		t.Errorf("expected redirect, got %d", resp.StatusCode)
	}

	// Install paths should pass the guard.
	req = httptest.NewRequest(http.MethodGet, "/_/install", nil)
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("app.Test install: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("install path got %d", resp.StatusCode)
	}
}

func TestStartServer_RespectsContextCancel(t *testing.T) {
	setLogger(logging.New())
	app := fiber.New()
	app.Get("/ping", func(c fiber.Ctx) error { return c.SendString("pong") })

	// StartServer takes an address rather than a listener, so the address has to
	// be free before it is handed over.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- StartServer(ctx, addr, app) }()

	// Wait for the server to answer before cancelling. Handing StartServer a
	// context that is already cancelled would have Shutdown find no listener to
	// close yet, so Listen would create one afterwards and serve on it for the
	// rest of the test binary — printing Fiber's banner to stdout at a moment of
	// its own choosing, which lands in the middle of another test's capture of
	// it. Waiting for the first answer proves Listen is past its banner already.
	waitForServer(t, "http://"+addr+"/ping")
	cancel()

	select {
	case err := <-done:
		// a.Shutdown returning nil is the expected path.
		if err != nil {
			t.Logf("StartServer exit: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("StartServer did not return after the context was cancelled")
	}
}

func TestInit_CreatesDirsAndDB(t *testing.T) {
	prev, _ := os.Getwd()
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(prev) })

	if err := Init(database.Config{Driver: database.DriverSQLite, DSN: database.DefaultSQLiteDSN}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	for _, d := range []string{"lc_uploads", "lc_digitals", "lc_base"} {
		if fi, err := os.Stat(d); err != nil || !fi.IsDir() {
			t.Errorf("expected dir %q: %v", d, err)
		}
	}
}

func TestValidateEABKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		key     string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid 84-char key (21*4)",
			key:     "v759H_lkZfpWpch1xFp8pEmLmpEV8hKxY0UWvIeSic7rvtmlTaCl_pq34ag9HbPUFF6fuCRWLYA03SRN03Qc",
			wantErr: false,
		},
		{
			name:    "valid 88-char key (22*4)",
			key:     "v759H_lkZfpWpch1xFp8pEmLmpEV8hKxY0UWvIeSic7rvtmlTaCl_pq34ag9HbPUFF6fuCRWLYA03SRN03QcABCD",
			wantErr: false,
		},
		{
			name:    "valid 86-char key (21*4+2)",
			key:     "v759H_lkZfpWpch1xFp8pEmLmpEV8hKxY0UWvIeSic7rvtmlTaCl_pq34ag9HbPUFF6fuCRWLYA03SRN03QcAB",
			wantErr: false,
		},
		{
			name:    "valid 87-char key (21*4+3)",
			key:     "v759H_lkZfpWpch1xFp8pEmLmpEV8hKxY0UWvIeSic7rvtmlTaCl_pq34ag9HbPUFF6fuCRWLYA03SRN03QcABC",
			wantErr: false,
		},
		{
			name:    "invalid 85-char key (21*4+1) - actual GTS output",
			key:     "v759H_lkZfpWpch1xFp8pEmLmpEV8hKxY0UWvIeSic7rvtmlTaCl_pq34ag9HbPUFF6fuCRWLYA03SRN03Qc_",
			wantErr: true,
			errMsg:  "invalid base64 length 85",
		},
		{
			name:    "invalid 81-char key (20*4+1)",
			key:     "v759H_lkZfpWpch1xFp8pEmLmpEV8hKxY0UWvIeSic7rvtmlTaCl_pq34ag9HbPUFF6fuCRWLYA03SRAB",
			wantErr: true,
			errMsg:  "invalid base64 length 81",
		},
		{
			name:    "invalid chars - dollar sign",
			key:     "abc$def",
			wantErr: true,
			errMsg:  "illegal character",
		},
		{
			name:    "invalid chars - plus (std base64, not base64url)",
			key:     "abc+def",
			wantErr: true,
			errMsg:  "illegal character",
		},
		{
			name:    "invalid chars - slash (std base64, not base64url)",
			key:     "abc/def",
			wantErr: true,
			errMsg:  "illegal character",
		},
		{
			name:    "invalid chars - equals (padding not allowed in RawURLEncoding)",
			key:     "abcd====",
			wantErr: true,
			errMsg:  "illegal character",
		},
		{
			name:    "empty key",
			key:     "",
			wantErr: true,
			errMsg:  "key is empty",
		},
		{
			name:    "valid base64url chars - hyphen",
			key:     "abcd-efg",
			wantErr: false,
		},
		{
			name:    "valid base64url chars - underscore",
			key:     "abcd_efg",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := validateEABKey(tt.key)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateEABKey() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err == nil {
					t.Errorf("validateEABKey() expected error containing %q, got nil", tt.errMsg)
				} else if !contains(err.Error(), tt.errMsg) {
					t.Errorf("validateEABKey() error = %q, want error containing %q", err.Error(), tt.errMsg)
				}
			}
		})
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestBackendDisplay(t *testing.T) {
	t.Parallel()

	tests := []struct {
		backend string
		want    string
	}{
		{"sqlc", "sqlc (generated queries)"},
		{"raw-sql", "raw-sql (hand-written queries)"},
		{"", "raw-sql (hand-written queries)"},
		{"unknown", "raw-sql (hand-written queries)"},
	}

	for _, tt := range tests {
		t.Run(tt.backend, func(t *testing.T) {
			got := backendDisplay(tt.backend)
			if got != tt.want {
				t.Errorf("backendDisplay(%q) = %q, want %q", tt.backend, got, tt.want)
			}
		})
	}
}

func TestPrintStartupInfoWithBackend(t *testing.T) {
	t.Parallel()

	// Initialize logger for test
	setLogger(logging.New())
	defer setLogger(nil)

	tests := []struct {
		name     string
		schema   string
		addr     string
		noSite   bool
		backend  string
		wantStrs []string
	}{
		{
			name:    "full output with site",
			schema:  "https",
			addr:    "example.com:443",
			noSite:  false,
			backend: "sqlc",
			wantStrs: []string{
				"🛒 dure-mycart",
				"Version:",
				"Backend: sqlc (generated queries)",
				"Cart UI: https://example.com:443/",
				"Admin UI: https://example.com:443/_/",
				"Database:",
			},
		},
		{
			name:    "no site mode",
			schema:  "http",
			addr:    "localhost:8080",
			noSite:  true,
			backend: "raw-sql",
			wantStrs: []string{
				"🛒 dure-mycart",
				"Backend: raw-sql",
				"Admin UI: http://localhost:8080/_/",
				"Database:",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			dbCfg := database.Config{Driver: "sqlite", DSN: ":memory:"}

			printStartupInfo(&buf, tt.schema, tt.addr, tt.noSite, dbCfg, tt.backend)

			output := buf.String()
			for _, want := range tt.wantStrs {
				if !strings.Contains(output, want) {
					t.Errorf("output missing %q\nGot:\n%s", want, output)
				}
			}

			// No site mode should not show Cart UI
			if tt.noSite && strings.Contains(output, "Cart UI:") {
				t.Error("no-site mode should not show Cart UI")
			}
		})
	}
}
