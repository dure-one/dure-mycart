package app

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dure-one/dure-mycart/pkg/logging"
)

// TestGenerateSelfSignedCert_DevMode tests self-signed certificate generation in dev mode
func TestGenerateSelfSignedCert_DevMode(t *testing.T) {
	// Initialize logger
	setLogger(logging.New())

	// Arrange
	domain := "localhost"
	certDir := t.TempDir()

	// Act
	err := generateSelfSignedCert([]string{domain}, certDir)

	// Assert
	if err != nil {
		t.Fatalf("generateSelfSignedCert failed: %v", err)
	}

	// Verify fullchain.pem exists
	fullchainPath := filepath.Join(certDir, "fullchain.pem")
	if _, err := os.Stat(fullchainPath); os.IsNotExist(err) {
		t.Errorf("fullchain.pem was not created")
	}

	// Verify privkey.pem exists
	privkeyPath := filepath.Join(certDir, "privkey.pem")
	if _, err := os.Stat(privkeyPath); os.IsNotExist(err) {
		t.Errorf("privkey.pem was not created")
	}

	// Verify fullchain.pem is valid PEM format
	certPEM, err := os.ReadFile(fullchainPath)
	if err != nil {
		t.Fatalf("failed to read fullchain.pem: %v", err)
	}

	block, _ := pem.Decode(certPEM)
	if block == nil {
		t.Fatalf("failed to decode PEM block from fullchain.pem")
	}

	if block.Type != "CERTIFICATE" {
		t.Errorf("expected PEM type CERTIFICATE, got %s", block.Type)
	}

	// Verify certificate can be parsed
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("failed to parse certificate: %v", err)
	}

	// Verify certificate fields
	if cert.Subject.CommonName != domain {
		t.Errorf("expected CommonName %s, got %s", domain, cert.Subject.CommonName)
	}

	if len(cert.DNSNames) == 0 || cert.DNSNames[0] != domain {
		t.Errorf("expected DNSNames to contain %s, got %v", domain, cert.DNSNames)
	}

	// Verify privkey.pem is valid PEM format
	keyPEM, err := os.ReadFile(privkeyPath)
	if err != nil {
		t.Fatalf("failed to read privkey.pem: %v", err)
	}

	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil {
		t.Fatalf("failed to decode PEM block from privkey.pem")
	}

	if keyBlock.Type != "EC PRIVATE KEY" {
		t.Errorf("expected PEM type EC PRIVATE KEY, got %s", keyBlock.Type)
	}

	// Verify private key can be parsed
	_, err = x509.ParseECPrivateKey(keyBlock.Bytes)
	if err != nil {
		t.Fatalf("failed to parse EC private key: %v", err)
	}
}

// TestGenerateSelfSignedCert_FilePermissions tests that cert files have correct permissions
func TestGenerateSelfSignedCert_FilePermissions(t *testing.T) {
	// Initialize logger
	setLogger(logging.New())

	// Arrange
	domain := "test.example.com"
	certDir := t.TempDir()

	// Act
	err := generateSelfSignedCert([]string{domain}, certDir)
	if err != nil {
		t.Fatalf("generateSelfSignedCert failed: %v", err)
	}

	// Assert - fullchain.pem should be 0600
	fullchainPath := filepath.Join(certDir, "fullchain.pem")
	info, err := os.Stat(fullchainPath)
	if err != nil {
		t.Fatalf("failed to stat fullchain.pem: %v", err)
	}

	if info.Mode().Perm() != 0600 {
		t.Errorf("expected fullchain.pem permissions 0600, got %o", info.Mode().Perm())
	}

	// Assert - privkey.pem should be 0600
	privkeyPath := filepath.Join(certDir, "privkey.pem")
	info, err = os.Stat(privkeyPath)
	if err != nil {
		t.Fatalf("failed to stat privkey.pem: %v", err)
	}

	if info.Mode().Perm() != 0600 {
		t.Errorf("expected privkey.pem permissions 0600, got %o", info.Mode().Perm())
	}
}

// TestGenerateSelfSignedCert_InvalidDirectory tests error handling for invalid directory
func TestGenerateSelfSignedCert_InvalidDirectory(t *testing.T) {
	// Initialize logger
	setLogger(logging.New())

	// Arrange - use a path that cannot be created (on most systems)
	domain := "test.example.com"
	certDir := "/dev/null/invalid/path"

	// Act
	err := generateSelfSignedCert([]string{domain}, certDir)

	// Assert - should return an error
	if err == nil {
		t.Error("expected error for invalid directory, got nil")
	}
}

// generateTestCertWithExpiry generates a PEM certificate that expires in the given duration
func generateTestCertWithExpiry(t *testing.T, expiresIn time.Duration) []byte {
	t.Helper()

	// Generate ECDSA private key
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("failed to generate private key: %v", err)
	}

	// Create certificate template
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName: "test.example.com",
		},
		NotBefore:             now,
		NotAfter:              now.Add(expiresIn),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{"test.example.com"},
	}

	// Create self-signed certificate
	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("failed to create certificate: %v", err)
	}

	// Encode to PEM
	certPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: certDER,
	})

	return certPEM
}

// TestCheckCertificateExpiry tests certificate expiry validation
func TestCheckCertificateExpiry(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		expiresIn      time.Duration
		renewThreshold time.Duration
		wantRenew      bool
	}{
		{
			name:           "cert with 90 days left",
			expiresIn:      90 * 24 * time.Hour,
			renewThreshold: 7 * 24 * time.Hour,
			wantRenew:      false,
		},
		{
			name:           "cert with 8 days left",
			expiresIn:      8 * 24 * time.Hour,
			renewThreshold: 7 * 24 * time.Hour,
			wantRenew:      false,
		},
		{
			name:           "cert with 7 days left - boundary",
			expiresIn:      7*24*time.Hour + time.Second, // +1s: x509 DER truncates sub-seconds, guard the boundary
			renewThreshold: 7 * 24 * time.Hour,
			wantRenew:      false, // Equal to threshold, still safe
		},
		{
			name:           "cert with 6 days left - RENEW",
			expiresIn:      6 * 24 * time.Hour,
			renewThreshold: 7 * 24 * time.Hour,
			wantRenew:      true,
		},
		{
			name:           "cert with 1 day left - RENEW",
			expiresIn:      24 * time.Hour,
			renewThreshold: 7 * 24 * time.Hour,
			wantRenew:      true,
		},
		{
			name:           "expired cert - RENEW",
			expiresIn:      -24 * time.Hour,
			renewThreshold: 7 * 24 * time.Hour,
			wantRenew:      true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			certPEM := generateTestCertWithExpiry(t, tt.expiresIn)

			daysLeft, shouldRenew, err := checkCertificateExpiry(certPEM, tt.renewThreshold)
			if err != nil {
				t.Fatalf("checkCertificateExpiry failed: %v", err)
			}

			if shouldRenew != tt.wantRenew {
				t.Errorf("shouldRenew = %v, want %v (daysLeft=%d)", shouldRenew, tt.wantRenew, daysLeft)
			}
		})
	}
}

// generateTestCertSignedBy creates a leaf cert whose Issuer matches the given org/cn.
func generateTestCertSignedBy(t *testing.T, issuerOrg, issuerCN string) []byte {
	t.Helper()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generateTestCertSignedBy: CA key: %v", err)
	}
	caTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{Organization: []string{issuerOrg}, CommonName: issuerCN},
		NotBefore:             time.Now().Add(-time.Minute),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("generateTestCertSignedBy: CA cert: %v", err)
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatalf("generateTestCertSignedBy: parse CA: %v", err)
	}
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generateTestCertSignedBy: leaf key: %v", err)
	}
	leafTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "test.example.com"},
		NotBefore:    time.Now().Add(-time.Minute),
		NotAfter:     time.Now().Add(90 * 24 * time.Hour),
		DNSNames:     []string{"test.example.com"},
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTemplate, caCert, &leafKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("generateTestCertSignedBy: leaf cert: %v", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER})
}

func TestCertIssuedByProvider(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		issuerOrg string
		issuerCN  string
		provider  string
		want      bool
	}{
		{name: "LE cert + letsencrypt", issuerOrg: "Let's Encrypt", issuerCN: "R3", provider: "letsencrypt", want: true},
		{name: "GTS cert + letsencrypt", issuerOrg: "Google Trust Services LLC", issuerCN: "GTS CA 1P5", provider: "letsencrypt", want: false},
		{name: "GTS cert + google", issuerOrg: "Google Trust Services LLC", issuerCN: "GTS CA 1P5", provider: "google", want: true},
		{name: "GTS cert + gts alias", issuerOrg: "Google Trust Services", issuerCN: "", provider: "gts", want: true},
		{name: "LE cert + google", issuerOrg: "Let's Encrypt", issuerCN: "R3", provider: "google", want: false},
		{name: "ZeroSSL cert + zerossl", issuerOrg: "ZeroSSL", issuerCN: "", provider: "zerossl", want: true},
		{name: "GTS cert + zerossl", issuerOrg: "Google Trust Services LLC", issuerCN: "", provider: "zerossl", want: false},
		{name: "unknown provider skips check", issuerOrg: "SomePKI", issuerCN: "", provider: "custom", want: true},
		{name: "empty provider defaults to letsencrypt mismatch", issuerOrg: "Google Trust Services LLC", issuerCN: "", provider: "", want: false},
		{name: "empty provider defaults to letsencrypt match", issuerOrg: "Let's Encrypt", issuerCN: "R10", provider: "", want: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			certPEM := generateTestCertSignedBy(t, tt.issuerOrg, tt.issuerCN)
			got, err := certIssuedByProvider(certPEM, tt.provider)
			if err != nil {
				t.Fatalf("certIssuedByProvider returned unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("certIssuedByProvider(org=%q, provider=%q) = %v, want %v",
					tt.issuerOrg, tt.provider, got, tt.want)
			}
		})
	}
}

func TestCertIssuedByProvider_InvalidPEM(t *testing.T) {
	t.Parallel()
	_, err := certIssuedByProvider([]byte("not a cert"), "letsencrypt")
	if err == nil {
		t.Error("expected error for invalid PEM, got nil")
	}
}

// TestCheckCertificateExpiry_InvalidPEM tests error handling for invalid PEM
func TestCheckCertificateExpiry_InvalidPEM(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		pemData []byte
	}{
		{
			name:    "empty data",
			pemData: []byte{},
		},
		{
			name:    "not PEM",
			pemData: []byte("not a PEM certificate"),
		},
		{
			name:    "PEM but not certificate",
			pemData: []byte("-----BEGIN RSA PRIVATE KEY-----\nMIIBOgIBAAJBAK\n-----END RSA PRIVATE KEY-----\n"),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, _, err := checkCertificateExpiry(tt.pemData, 7*24*time.Hour)
			if err == nil {
				t.Error("expected error for invalid PEM, got nil")
			}
		})
	}
}
