package app

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

// startTLSWithCert loads a TLS certificate from MYCART_TLS_CERT / MYCART_TLS_KEY,
// validates the pair at startup, and runs the HTTPS server. If httpAddr is set, the
// Fiber app also listens on plain HTTP at that address. Returns an error immediately
// if the cert file is missing, the key pair is invalid, or the certificate is expired.
func startTLSWithCert(app *fiber.App, httpAddr, httpsAddr string) error {
	certPEM, err := loadPEM("MYCART_TLS_CERT", "/certs/fullchain.pem")
	if err != nil {
		return err
	}
	keyPEM, err := loadPEM("MYCART_TLS_KEY", "/certs/privkey.pem")
	if err != nil {
		return err
	}

	tlsCert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return fmt.Errorf("invalid TLS cert/key pair: %w", err)
	}

	leaf, err := x509.ParseCertificate(tlsCert.Certificate[0])
	if err != nil {
		return fmt.Errorf("failed to parse leaf certificate: %w", err)
	}
	now := time.Now()
	if now.Before(leaf.NotBefore) {
		return fmt.Errorf("TLS certificate not valid until %v", leaf.NotBefore)
	}
	if now.After(leaf.NotAfter) {
		return fmt.Errorf("TLS certificate expired on %v", leaf.NotAfter)
	}
	if time.Until(leaf.NotAfter) < 30*24*time.Hour {
		if lg := logger(); lg != nil {
			lg.Warn().Msgf("TLS certificate expires in %d days on %v",
				int(time.Until(leaf.NotAfter).Hours()/24), leaf.NotAfter)
		}
	}
	if lg := logger(); lg != nil {
		lg.Info().Msgf("TLS certificate loaded: subject=%s, expires=%v",
			leaf.Subject.CommonName, leaf.NotAfter)
	}

	go StartHealthServer(":9090", nil)

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{tlsCert},
		MinVersion:   tls.VersionTLS12,
		NextProtos:   []string{"http/1.1"},
	}

	errCh := make(chan error, 2)

	if httpAddr != "" {
		go func() {
			if lg := logger(); lg != nil {
				lg.Info().Msgf("Starting HTTP server on %s", httpAddr)
			}
			if err := startHTTP(httpAddr, app); err != nil {
				errCh <- err
			}
		}()
	}

	go func() {
		if lg := logger(); lg != nil {
			lg.Info().Msgf("Starting HTTPS server on %s", httpsAddr)
		}
		ln, err := tls.Listen("tcp", httpsAddr, tlsConfig)
		if err != nil {
			errCh <- fmt.Errorf("failed to start HTTPS listener: %w", err)
			return
		}
		if err := app.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}); err != nil {
			errCh <- fmt.Errorf("HTTPS server error: %w", err)
		}
	}()

	return <-errCh
}

// loadPEM resolves TLS PEM data from env var envKey.
// Priority: (1) raw PEM content (starts with "-----BEGIN"), (2) base64-encoded
// PEM (decodes to PEM), (3) file path; if unset, defaultPath is used.
func loadPEM(envKey, defaultPath string) ([]byte, error) {
	val := os.Getenv(envKey)
	if strings.HasPrefix(val, "-----BEGIN") {
		return []byte(val), nil
	}
	if val != "" {
		if dec, err := base64.StdEncoding.DecodeString(val); err == nil && strings.HasPrefix(string(dec), "-----BEGIN") {
			return dec, nil
		}
		// treat as file path
		data, err := os.ReadFile(val)
		if err != nil {
			return nil, fmt.Errorf("%s: cannot read %s: %w", envKey, val, err)
		}
		return data, nil
	}
	data, err := os.ReadFile(defaultPath)
	if err != nil {
		return nil, fmt.Errorf("%s: cannot read %s: %w", envKey, defaultPath, err)
	}
	return data, nil
}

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
