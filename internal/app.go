package app

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"

	"github.com/dure-one/dure-mycart/internal/database"
	"github.com/dure-one/dure-mycart/internal/middleware"
	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/internal/queries"
	"github.com/dure-one/dure-mycart/internal/responder"
	"github.com/dure-one/dure-mycart/internal/routes"
	"github.com/dure-one/dure-mycart/internal/seo"
	"github.com/dure-one/dure-mycart/internal/waf"
	"github.com/dure-one/dure-mycart/migrations"
	"github.com/dure-one/dure-mycart/pkg/cloudflare"
	"github.com/dure-one/dure-mycart/pkg/logging"
	"github.com/dure-one/dure-mycart/pkg/security"
	"github.com/dure-one/dure-mycart/pkg/update"
)

const (
	// DefaultBodyLimit is the maximum request body size (50MB)
	DefaultBodyLimit = 50 * 1024 * 1024
	// DefaultHTTPSPort is the default HTTPS port
	DefaultHTTPSPort = ":443"
)

// Process-wide state that NewApp installs and the rest of the package reads.
//
// Both are written by NewApp and read from goroutines that outlive the call it
// makes them in: the Fiber logger middleware holds the logger, and the listen
// goroutine inside StartServer reads both. As plain variables that is a data
// race — reported under -race between NewApp and a goroutine left running by an
// earlier NewApp in the same process, which is what a test binary does — so
// access is atomic and the ordering is defined rather than merely unlikely.
var (
	devMode atomic.Bool
	appLog  atomic.Pointer[logging.Log]
)

// DevMode reports whether the application is in development mode. It is false
// until NewApp has run.
func DevMode() bool { return devMode.Load() }

// setDevMode sets the development mode flag.
func setDevMode(dev bool) { devMode.Store(dev) }

// logger returns the process-wide logger, or nil before NewApp has run.
func logger() *logging.Log { return appLog.Load() }

// setLogger installs the process-wide logger.
func setLogger(l *logging.Log) { appLog.Store(l) }

// NewApp initializes and starts the web application
func NewApp(dbCfg database.Config, httpAddr, httpsAddr string, noSite, appDev bool, backend string) error {
	lg := logging.New()
	setDevMode(appDev)
	setLogger(lg)

	schema, mainAddr := determineSchemaAndAddr(httpAddr, httpsAddr)

	if err := Init(dbCfg); err != nil {
		return err
	}

	// Start responder workers in background
	startResponderWorkers(context.Background())

	// Load CDN rules on startup.
	loadCDNRules()

	// The WAF has to exist before the app is built: its middleware is mounted
	// ahead of every route. A rule set that fails to load is logged and the
	// shop starts without the WAF rather than not starting at all.
	wafCtx, stopWAF := context.WithCancel(context.Background())
	defer stopWAF()
	startWAF(wafCtx)

	app, err := setupFiberApp(noSite)
	if err != nil {
		return err
	}

	setupRoutes(app, noSite)
	printStartupInfo(os.Stdout, schema, mainAddr, noSite, dbCfg, backend)

	// Start both HTTP and HTTPS servers when both are provided
	if httpsAddr != "" && httpAddr != "" {
		return startBothServers(app, httpAddr, httpsAddr)
	}

	if schema == "https" {
		return startHTTPS(app, mainAddr, httpsAddr)
	}

	return startHTTP(mainAddr, app)
}

// validateEABKey validates an unpadded base64url external-account key.
func validateEABKey(key string) error {
	if key == "" {
		return fmt.Errorf("key is empty")
	}

	for _, r := range key {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_' {
			continue
		}
		return fmt.Errorf("illegal character %q", r)
	}

	if len(key)%4 == 1 {
		return fmt.Errorf("invalid base64 length %d", len(key))
	}
	if _, err := base64.RawURLEncoding.DecodeString(key); err != nil {
		return fmt.Errorf("invalid base64url key: %w", err)
	}
	return nil
}

// startWAF creates the process-wide WAF manager, applies the stored settings and
// starts the IP list refresher.
func startWAF(ctx context.Context) {
	m := waf.New(database.DirBase+"/waf", queries.DB(), nil)
	waf.SetDefault(m)
	if err := m.Apply(ctx); err != nil {
		logger().Error().Err(err).Msg("waf disabled: could not load")
	}
	go m.Run(ctx)
}

// determineSchemaAndAddr determines the schema and main address based on the provided parameters.
func determineSchemaAndAddr(httpAddr, httpsAddr string) (schema, mainAddr string) {
	if httpsAddr != "" {
		return "https", httpsAddr
	}
	return "http", httpAddr
}

// setupFiberApp configures and returns a Fiber application instance.
func setupFiberApp(noSite bool) (*fiber.App, error) {
	// Fetch Cloudflare IP ranges so c.IP() reads CF-Connecting-IP only when
	// the direct connection actually comes from a Cloudflare edge node.
	// Falls back to a static list if the fetch fails; logs a warning.
	cfRanges := cloudflare.FetchRanges(func(msg string) {
		if l := logger(); l != nil {
			l.Warn().Msg(msg)
		}
	})

	config := fiber.Config{
		BodyLimit: DefaultBodyLimit,
		// Trust loopback/private proxies so c.Scheme() (and therefore the
		// Secure cookie flag and generated payment URLs) honors
		// X-Forwarded-Proto from a TLS-terminating reverse proxy, while
		// spoofed headers from direct clients are ignored.
		// CF-Connecting-IP is trusted only when the direct connection is from
		// a known Cloudflare IP; prevents header spoofing on direct requests.
		TrustProxy:         true,
		ProxyHeader:        "CF-Connecting-IP",
		EnableIPValidation: true,
		TrustProxyConfig: fiber.TrustProxyConfig{
			Loopback: true,
			Private:  true,
			Proxies:  cfRanges,
		},
	}

	// Site is now a SPA, no need for HTML templates

	app := fiber.New(config)
	middleware.Fiber(app, logger().Logger)
	app.Use(middleware.CacheControl())

	// After the access log and recover, before any route, so every request,
	// API and static assets alike, is inspected while the WAF is active.
	if m := waf.Default(); m != nil {
		app.Use(m.Middleware())
	}

	return app, nil
}

// setupRoutes configures application routes.
func setupRoutes(app *fiber.App, noSite bool) {
	// Health check endpoint for liveness probes (Horust, k8s, load balancers)
	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Public image uploads only. Digital products (lc_digitals) are
	// intentionally NOT served statically: purchased files are delivered by
	// email and admins download them via an authenticated endpoint
	// (/api/_/products/:id/digital/:file_id/download).
	app.Use("/uploads", static.New("./lc_uploads"))

	// CDN middleware (runs on every request; must be before routes).
	app.Use(seo.CDNMiddleware())

	// Register gofiber-swagger for OpenAPI spec generation.
	// Serves UI at /_/swagger (admin-only), generates spec at startup.
	if err := routes.RegisterSwagger(app); err != nil {
		logging.New().ErrorStack(fmt.Errorf("register swagger: %w", err))
	}

	// Setup reverse proxy routes from environment configuration
	if err := SetupProxyRoutes(app); err != nil {
		if lg := logger(); lg != nil {
			lg.Err(err).Msg("Failed to setup reverse proxy routes")
		}
	}

	// Register API routes before InstallCheck so /api/install is reachable on first boot.
	routes.ApiPrivateRoutes(app)
	if !noSite {
		routes.ApiPublicRoutes(app)
	}

	// InstallCheck must run before SPA handlers: the SPA middleware serves
	// index.html without calling c.Next(), so a guard registered after it
	// never executes for /_/ paths.
	app.Use(InstallCheck)

	if !noSite {
		routes.SiteRoutes(app)
	}
	routes.AdminRoutes(app)

	routes.NotFoundRoute(app, noSite)
}

// loadCDNRules loads SEO CDN rules from the database on startup.
func loadCDNRules() {
	db := queries.DB()
	if db == nil {
		return // Database not yet initialized.
	}
	ctx := context.Background()
	s, err := queries.GetSettingByGroup[models.SEO](ctx, db)
	if err == nil {
		seo.StoreCDN(s)
	}
}

// printStartupInfo writes the application startup information to w.
//
// The writer is a parameter rather than stdout directly so the banner can be
// read back without swapping os.Stdout process-wide, which is a global the
// server goroutines also write to.
func printStartupInfo(w io.Writer, schema, mainAddr string, noSite bool, dbCfg database.Config, backend string) {
	fmt.Fprint(w, "🛒 dure-mycart - open source shopping-cart in 1 file\n")

	// Show version info (always)
	ver := update.VersionInfo()
	version := "v0.0.0"
	commit := "00000000"
	if ver != nil && ver.CurrentVersion != "" {
		version = ver.CurrentVersion
	}
	if ver != nil && ver.GitCommit != "" {
		if len(ver.GitCommit) > 8 {
			commit = ver.GitCommit[:8]
		} else {
			commit = ver.GitCommit
		}
	}
	fmt.Fprintf(w, "├─ Version: %s (%s)\n", version, commit)
	fmt.Fprintf(w, "├─ Backend: %s\n", backendDisplay(backend))

	if !noSite {
		fmt.Fprintf(w, "├─ Cart UI: %s://%s/\n", schema, mainAddr)
	}
	fmt.Fprintf(w, "├─ Admin UI: %s://%s/_/\n", schema, mainAddr)
	fmt.Fprintf(w, "├─ Database: %s (%s)\n", dbCfg.Driver, dbCfg.Redacted())
	fmt.Fprintf(w, "├─ API Docs: %s://%s/_/swagger\n", schema, mainAddr)

	// XMPP WebSocket discovery status
	xmppDomain := os.Getenv("MYCART_DOMAIN")
	if xmppDomain == "" {
		xmppDomain = os.Getenv("XMPP_DOMAIN")
	}
	if xmppDomain != "" {
		wsPath := os.Getenv("XMPP_WEBSOCKET_PATH")
		if wsPath == "" {
			wsPath = "/xmpp-websocket"
		}
		fmt.Fprintf(w, "└─ XMPP WebSocket: wss://%s%s (advertised)\n", xmppDomain, wsPath)
	} else {
		fmt.Fprintf(w, "└─ XMPP WebSocket: not configured\n")
	}
}

func backendDisplay(b string) string {
	switch b {
	case "sqlc":
		return "sqlc (generated queries)"
	default:
		return "raw-sql (hand-written queries)"
	}
}

// startResponderWorkers starts XMPP worker and cron runner in background
func startResponderWorkers(ctx context.Context) {
	db := queries.DB()

	// Load responder settings
	var settings models.ResponderSettings
	settingsCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := db.GetSettingByGroup(settingsCtx, &settings); err != nil {
		// Settings not configured yet, skip workers
		return
	}

	// Only start XMPP worker if settings are configured
	var xmppWorker *responder.XMPPWorker
	if settings.XMPPJID != "" && settings.XMPPPassword != "" {
		xmppWorker = responder.NewXMPPWorker(&settings, db)
		go func() {
			if err := xmppWorker.Start(ctx); err != nil && err != context.Canceled {
				if lg := logger(); lg != nil {
					lg.Err(err).Msg("XMPP worker error")
				}
			}
		}()
	}

	// Start cron runner
	cronRunner := responder.NewCronRunner(db, xmppWorker)
	go func() {
		if err := cronRunner.Start(ctx); err != nil && err != context.Canceled {
			if lg := logger(); lg != nil {
				lg.Err(err).Msg("Cron runner error")
			}
		}
	}()
}

// RunCronJob executes a single cron job and exits (called by system crontab).
func RunCronJob(dbcfg database.Config, jobType string) error {
	ctx := context.Background()

	if err := queries.New(dbcfg, migrations.Embed()); err != nil {
		return fmt.Errorf("database init: %w", err)
	}

	db := queries.DB()

	// Load responder settings
	var settings models.ResponderSettings
	if _, err := db.GetSettingByGroup(ctx, &settings); err != nil {
		return fmt.Errorf("load settings: %w", err)
	}

	// Create XMPP worker ONLY if all conditions are met
	var xmppWorker *responder.XMPPWorker
	if shouldEnableXMPP(ctx, db, &settings, jobType) {
		// Decrypt password before use
		decryptedPwd, err := security.DecryptPassword(settings.XMPPPassword, security.GetEncryptionKey())
		if err != nil {
			return fmt.Errorf("decrypt password: %w", err)
		}
		settings.XMPPPassword = decryptedPwd
		xmppWorker = responder.NewXMPPWorker(&settings, db)
	}

	// Create runner and execute the specific job
	cronRunner := responder.NewCronRunner(db, xmppWorker)

	// Execute job using the runner's method
	if err := cronRunner.ExecuteJob(ctx, jobType); err != nil {
		return fmt.Errorf("execute job %s: %w", jobType, err)
	}

	return nil
}

// shouldEnableXMPP checks all conditions before enabling XMPP connection
func shouldEnableXMPP(ctx context.Context, db *queries.Base, settings *models.ResponderSettings, jobType string) bool {
	// Condition 1: Only for xmpp_check job type
	if jobType != "xmpp_check" {
		return false
	}

	// Condition 2: XMPP toggle must be enabled
	if !settings.Enabled {
		return false
	}

	// Condition 3: Credentials must be configured
	if settings.XMPPJID == "" || settings.XMPPPassword == "" {
		return false
	}

	// Condition 4: xmpp_check job must be enabled in crontab
	jobs, err := db.ListCrontabJobs(ctx)
	if err != nil {
		return false
	}

	for _, job := range jobs {
		if job.JobType == "xmpp_check" && job.Enabled {
			return true
		}
	}

	return false
}
