package app

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"

	"github.com/gofiber/fiber/v3"
)

// getProviderDisplayName returns human-readable ACME provider name.
func getProviderDisplayName(provider string) string {
	switch provider {
	case "letsencrypt":
		return "Let's Encrypt"
	case "google", "gts":
		return "Google Trust Services"
	case "zerossl":
		return "ZeroSSL"
	default:
		return provider
	}
}

// getACMEStepMessage returns the message for each ACME acquisition step.
func getACMEStepMessage(step int) string {
	switch step {
	case 2:
		return "Waiting for HTTPS connection to trigger ACME challenge"
	case 3:
		return "ACME HTTP-01 challenge in progress"
	case 4:
		return "Waiting for CA validation"
	default:
		return "Acquiring certificate..."
	}
}

// serveCertWaitPage serves a status page while waiting for TLS certificate.
func serveCertWaitPage(w http.ResponseWriter, r *http.Request, startTime time.Time) {
	elapsed := time.Since(startTime)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Refresh", "5") // Auto-refresh every 5 seconds
	w.WriteHeader(http.StatusServiceUnavailable)

	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>Certificate Acquisition in Progress</title>
	<style>
		body { font-family: system-ui, sans-serif; max-width: 600px; margin: 100px auto; padding: 20px; }
		.status { background: #fff3cd; border-left: 4px solid #ffc107; padding: 20px; margin: 20px 0; }
		.time { font-family: monospace; font-size: 1.2em; color: #333; }
		.spinner { display: inline-block; width: 20px; height: 20px; border: 3px solid #f3f3f3;
			border-top: 3px solid #ffc107; border-radius: 50%%; animation: spin 1s linear infinite; }
		@keyframes spin { 0%% { transform: rotate(0deg); } 100%% { transform: rotate(360deg); } }
	</style>
</head>
<body>
	<h1>🔒 Certificate Acquisition in Progress</h1>
	<div class="status">
		<p><span class="spinner"></span> Acquiring TLS certificate from Let's Encrypt...</p>
		<p>Elapsed time: <span class="time">%s</span></p>
		<p><small>This page will automatically refresh and redirect once the certificate is ready.</small></p>
	</div>
	<p><small>Domain: %s | Server started: %s</small></p>
</body>
</html>`,
		elapsed.Round(time.Second),
		r.Host,
		startTime.Format("2006-01-02 15:04:05 MST"),
	)
}

// acmeProvisioningHandler returns an http.Handler that shows a certificate
// provisioning status page for non-challenge HTTP requests.
func acmeProvisioningHandler() http.Handler {
	start := time.Now()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serveCertWaitPage(w, r, start)
	})
}

// getACMEClient returns a configured ACME client based on environment variables.
// Supports Let's Encrypt (default), Google Trust Services, and ZeroSSL.
func getACMEClient() (*acme.Client, error) {
	provider := strings.ToLower(os.Getenv("ACME_PROVIDER"))
	if provider == "" {
		provider = "letsencrypt"
	}

	staging := strings.ToLower(os.Getenv("ACME_STAGING")) == "true"
	directoryURL := os.Getenv("ACME_DIRECTORY_URL")

	// Set default directory URLs if not explicitly provided
	if directoryURL == "" {
		switch provider {
		case "letsencrypt":
			if staging {
				directoryURL = "https://acme-staging-v02.api.letsencrypt.org/directory"
			} else {
				directoryURL = "https://acme-v02.api.letsencrypt.org/directory"
			}
		case "google", "gts":
			if staging {
				directoryURL = "https://dv.acme-v02.test-api.pki.goog/directory"
			} else {
				directoryURL = "https://dv.acme-v02.api.pki.goog/directory"
			}
		case "zerossl":
			directoryURL = "https://acme.zerossl.com/v2/DV90"
		default:
			return nil, fmt.Errorf("unsupported ACME provider: %s (supported: letsencrypt, google, zerossl)", provider)
		}
	}

	client := &acme.Client{
		DirectoryURL: directoryURL,
	}

	if lg := logger(); lg != nil {
		lg.Info().Msgf("ACME provider: %s, directory: %s", getProviderDisplayName(provider), directoryURL)
	}
	return client, nil
}

// getEAB returns External Account Binding for providers that require it (GTS, ZeroSSL with EAB).
// Returns nil if not configured or not required.
func getEAB() (*acme.ExternalAccountBinding, error) {
	provider := strings.ToLower(os.Getenv("ACME_PROVIDER"))

	switch provider {
	case "google", "gts":
		kid := os.Getenv("GTS_EAB_KID")
		b64HmacKey := os.Getenv("GTS_EAB_HMAC_KEY")

		if kid == "" || b64HmacKey == "" {
			return nil, fmt.Errorf("GTS_EAB_KID and GTS_EAB_HMAC_KEY required for Google Trust Services")
		}

		if err := validateEABKey(b64HmacKey); err != nil {
			return nil, fmt.Errorf("invalid GTS_EAB_HMAC_KEY: %w (check gcloud output - key may be truncated or malformed)", err)
		}

		hmacKey, err := base64.RawURLEncoding.DecodeString(b64HmacKey)
		if err != nil {
			return nil, fmt.Errorf("failed to decode GTS_EAB_HMAC_KEY: %w", err)
		}

		kidPrefix := kid
		if len(kid) > 8 {
			kidPrefix = kid[:8] + "..."
		}
		if lg := logger(); lg != nil {
			lg.Info().Msgf("Using External Account Binding (KID: %s)", kidPrefix)
		}

		return &acme.ExternalAccountBinding{KID: kid, Key: hmacKey}, nil

	case "zerossl":
		kid := os.Getenv("ZEROSSL_EAB_KID")
		b64HmacKey := os.Getenv("ZEROSSL_EAB_HMAC_KEY")

		if kid == "" || b64HmacKey == "" {
			return nil, fmt.Errorf("ZEROSSL_EAB_KID and ZEROSSL_EAB_HMAC_KEY required for ZeroSSL")
		}

		// HMAC key from ZeroSSL dashboard is Base64URL-encoded — decode to []byte
		hmacKey, err := base64.RawURLEncoding.DecodeString(b64HmacKey)
		if err != nil {
			return nil, fmt.Errorf("failed to decode ZEROSSL_EAB_HMAC_KEY: %w", err)
		}

		kidPrefix := kid
		if len(kid) > 8 {
			kidPrefix = kid[:8] + "..."
		}
		if lg := logger(); lg != nil {
			lg.Info().Msgf("Using External Account Binding (KID: %s)", kidPrefix)
		}

		return &acme.ExternalAccountBinding{KID: kid, Key: hmacKey}, nil

	default:
		return nil, nil
	}
}

// probeACMEDirectory verifies the ACME provider is reachable by fetching its
// directory. Called at startup so a misconfigured provider (wrong URL, network
// block, bad EAB) surfaces immediately rather than 90 days later at renewal.
func probeACMEDirectory(ctx context.Context, client *acme.Client) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, err := client.Discover(ctx); err != nil {
		return fmt.Errorf("ACME directory unreachable at %s: %w", client.DirectoryURL, err)
	}
	return nil
}

// getAllowedDomains returns all domains that should be allowed in autocert.
// Includes MYCART_DOMAIN and optionally xmpp.MYCART_DOMAIN for XMPP SRV compatibility.
func getAllowedDomains() []string {
	domains := []string{}

	mycartDomain := os.Getenv("MYCART_DOMAIN")
	if mycartDomain == "" {
		return domains
	}

	domains = append(domains, mycartDomain)

	// Add xmpp subdomain for XMPP SRV record compatibility
	// This ensures the certificate works when clients connect via xmpp.domain.com
	xmppDomain := "xmpp." + mycartDomain
	domains = append(domains, xmppDomain)

	return domains
}

// wrapGetCertificate wraps autocert.Manager.GetCertificate to surface ACME
// errors (rate limits, validation failures) to the health server. autocert
// swallows these inside the TLS handshake; Fiber's error handler never sees them.
func wrapGetCertificate(m *autocert.Manager) func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
		cert, err := m.GetCertificate(hello)
		if err != nil {
			if lg := logger(); lg != nil {
				lg.Error().Err(err).Msg("[AUTOCERT] certificate error")
			}
			// Benign: client sent no SNI, an unknown host, or an invalid name.
			// These are scanner/bot noise — do not mark the container unhealthy.
			if !strings.HasPrefix(err.Error(), "acme/autocert:") {
				// Real failure: CA rejection, network error, context deadline, etc.
				SetACMEError(err)
			}
			return nil, err
		}
		ClearACMEError()
		return cert, nil
	}
}

// startBothServers starts both HTTP and HTTPS servers concurrently.
// HTTP server handles autocert HTTP-01 challenges, HTTPS serves the application.
func startBothServers(app *fiber.App, httpAddr, httpsAddr string) error {
	// Get allowed domains for autocert
	domains := getAllowedDomains()
	if len(domains) == 0 {
		domains = []string{extractHostOnly(httpsAddr)}
	}

	// Configure ACME client
	acmeClient, err := getACMEClient()
	if err != nil {
		return fmt.Errorf("failed to configure ACME client: %w", err)
	}

	// Only probe when MYCART_DOMAIN is set: without it the process is not in
	// production HTTPS mode and there is no meaningful provider to check.
	if os.Getenv("MYCART_DOMAIN") != "" {
		if err := probeACMEDirectory(context.Background(), acmeClient); err != nil {
			if lg := logger(); lg != nil {
				lg.Error().Err(err).Msg("ACME connectivity check failed — cannot obtain or renew certificates")
			}
			return err
		}
	}

	// Get External Account Binding if required
	eab, err := getEAB()
	if err != nil {
		return fmt.Errorf("failed to configure EAB: %w", err)
	}

	// Get email for registration
	email := os.Getenv("ACME_EMAIL")
	if email == "" && len(domains) > 0 {
		email = "admin@" + domains[0]
	}

	domainWhitelist := autocert.HostWhitelist(domains...)
	manager := &autocert.Manager{
		Prompt: autocert.AcceptTOS,
		HostPolicy: func(ctx context.Context, host string) error {
			if host == "" {
				return fmt.Errorf("autocert: empty server name rejected")
			}
			return domainWhitelist(ctx, host)
		},
		Cache:                  autocert.DirCache("./lc_certs"),
		Email:                  email,
		Client:                 acmeClient,
		ExternalAccountBinding: eab,
	}

	// Export certificates to PEM format for xmpp-proxy
	exportCertificatesToPEM(manager, domains)

	// Start internal health server (not exposed externally) for Docker healthcheck.
	go StartHealthServer(":9090", nil)

	wrappedGetCert := wrapGetCertificate(manager)

	errCh := make(chan error, 2)

	// Start HTTP server for autocert HTTP-01 challenge
	go func() {
		if lg := logger(); lg != nil {
			lg.Info().Msgf("Starting HTTP server on %s for ACME challenges", httpAddr)
		}
		httpSrv := &http.Server{
			Addr:    httpAddr,
			Handler: manager.HTTPHandler(acmeProvisioningHandler()),
		}
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("HTTP server error: %w", err)
		}
	}()

	// Start HTTPS server
	go func() {
		if lg := logger(); lg != nil {
			lg.Info().Msgf("Starting HTTPS server on %s", httpsAddr)
		}
		httpsNextProtos := []string{
			"http/1.1",   // HTTP/1.1 (h2 removed: Fiber v3 via custom listener doesn't support HTTP/2)
			"acme-tls/1", // ACME TLS-ALPN-01 challenge
		}
		if strings.ToLower(os.Getenv("ACME_PROVIDER")) == "zerossl" {
			// ZeroSSL uses HTTP-01 only; acme-tls/1 not needed and can interfere
			httpsNextProtos = []string{"http/1.1"}
		}
		cfgTLS := &tls.Config{
			GetCertificate: wrappedGetCert,
			NextProtos:     httpsNextProtos,
		}

		ln, err := tls.Listen("tcp", httpsAddr, cfgTLS)
		if err != nil {
			errCh <- fmt.Errorf("failed to start HTTPS server: %w", err)
			return
		}

		if err := app.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}); err != nil {
			errCh <- fmt.Errorf("HTTPS server error: %w", err)
		}
	}()

	// Wait for either server to error
	return <-errCh
}

// startHTTPS starts the server with HTTPS support and automatic TLS.
func startHTTPS(app *fiber.App, mainAddr, httpsAddr string) error {
	// Get allowed domains for autocert
	domains := getAllowedDomains()
	if len(domains) == 0 {
		domains = []string{extractHostOnly(mainAddr)}
	}

	// Configure ACME client
	acmeClient, err := getACMEClient()
	if err != nil {
		return fmt.Errorf("failed to configure ACME client: %w", err)
	}

	if os.Getenv("MYCART_DOMAIN") != "" {
		if err := probeACMEDirectory(context.Background(), acmeClient); err != nil {
			if lg := logger(); lg != nil {
				lg.Error().Err(err).Msg("ACME connectivity check failed — cannot obtain or renew certificates")
			}
			return err
		}
	}

	// Get External Account Binding if required
	eab, err := getEAB()
	if err != nil {
		return fmt.Errorf("failed to configure EAB: %w", err)
	}

	// Get email for registration
	email := os.Getenv("ACME_EMAIL")
	if email == "" && len(domains) > 0 {
		email = "admin@" + domains[0]
	}

	domainWhitelist2 := autocert.HostWhitelist(domains...)
	manager := &autocert.Manager{
		Prompt: autocert.AcceptTOS,
		HostPolicy: func(ctx context.Context, host string) error {
			if host == "" {
				return fmt.Errorf("autocert: empty server name rejected")
			}
			return domainWhitelist2(ctx, host)
		},
		Cache:                  autocert.DirCache("./lc_certs"),
		Email:                  email,
		Client:                 acmeClient,
		ExternalAccountBinding: eab,
	}

	// Export certificates to PEM format for xmpp-proxy
	exportCertificatesToPEM(manager, domains)

	// Start internal health server (not exposed externally) for Docker healthcheck.
	go StartHealthServer(":9090", nil)

	tlsNextProtos := []string{
		"http/1.1",   // HTTP/1.1 (h2 removed: Fiber v3 via custom listener doesn't support HTTP/2)
		"acme-tls/1", // ACME TLS-ALPN-01 challenge
	}
	if strings.ToLower(os.Getenv("ACME_PROVIDER")) == "zerossl" {
		// ZeroSSL uses HTTP-01 only; acme-tls/1 not needed and can interfere
		tlsNextProtos = []string{"http/1.1"}
	}
	cfgTLS := &tls.Config{
		GetCertificate: wrapGetCertificate(manager),
		NextProtos:     tlsNextProtos,
	}

	listenAddr := DefaultHTTPSPort
	if httpsAddr != "" {
		listenAddr = httpsAddr
	}

	ln, err := tls.Listen("tcp", listenAddr, cfgTLS)
	if err != nil {
		if lg := logger(); lg != nil {
			lg.Err(err).Send()
		}
		os.Exit(1)
	}

	if err := app.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}); err != nil {
		if lg := logger(); lg != nil {
			lg.Err(err).Send()
		}
		os.Exit(1)
	}

	return nil
}

// extractHostOnly extracts only the host from the address, removing the port.
func extractHostOnly(addr string) string {
	if !strings.Contains(addr, ":") {
		return addr
	}

	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}

	return addr
}

// startHTTP starts the HTTP server with graceful shutdown support.
func startHTTP(mainAddr string, app *fiber.App) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if DevMode() {
		return StartServer(ctx, mainAddr, app)
	}

	idleConnsClosed := make(chan struct{})

	go handleShutdown(ctx, app, idleConnsClosed)
	go func() {
		if err := StartServer(ctx, mainAddr, app); err != nil {
			logger().Err(err).Send()
		}
	}()

	<-idleConnsClosed
	return nil
}

// handleShutdown handles application shutdown signals.
func handleShutdown(ctx context.Context, app *fiber.App, idleConnsClosed chan struct{}) {
	sigint := make(chan os.Signal, 1)
	signal.Notify(sigint, os.Interrupt)
	<-sigint

	if err := app.Shutdown(); err != nil {
		logger().Err(err).Send()
	}

	close(idleConnsClosed)
}

// StartServer starts the server and handles graceful shutdown.
func StartServer(ctx context.Context, addr string, a *fiber.App) error {
	// Buffered, so the listen goroutine can always report its error and exit.
	// Unbuffered it blocks on the send forever when the shutdown path below has
	// already returned — a goroutine leaked for the life of the process.
	errCh := make(chan error, 1)

	go func() {
		if err := a.Listen(addr, fiber.ListenConfig{DisableStartupMessage: true}); err != nil {
			logger().Err(err).Send()
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		err := errors.New("shutdown signal received, closing server")
		logger().Err(err).Send()
		return a.Shutdown()
	case err := <-errCh:
		return err
	}
}
