package localcert

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func readCertificate(t *testing.T, path string) *x509.Certificate {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		t.Fatal("missing PEM block")
	}
	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	return certificate
}
func TestTrustNameAndExpiry(t *testing.T) {
	now := time.Now()
	directory := filepath.Join(t.TempDir(), "valid")
	if err := Create(directory, false, now); err != nil {
		t.Fatal(err)
	}
	ca := readCertificate(t, filepath.Join(directory, "ca.pem"))
	leaf := readCertificate(t, filepath.Join(directory, "server.pem"))
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	options := x509.VerifyOptions{Roots: roots, DNSName: "tasknet.test", CurrentTime: now}
	if _, err := leaf.Verify(options); err != nil {
		t.Fatal(err)
	}
	options.DNSName = "other.tasknet.test"
	var hostnameError x509.HostnameError
	if _, err := leaf.Verify(options); !errors.As(err, &hostnameError) {
		t.Fatalf("want name failure: %v", err)
	}
	options.DNSName = "tasknet.test"
	options.Roots = x509.NewCertPool()
	var authorityError x509.UnknownAuthorityError
	if _, err := leaf.Verify(options); !errors.As(err, &authorityError) {
		t.Fatalf("want trust failure: %v", err)
	}
	expired := filepath.Join(t.TempDir(), "expired")
	if err := Create(expired, true, now); err != nil {
		t.Fatal(err)
	}
	roots = x509.NewCertPool()
	roots.AddCert(readCertificate(t, filepath.Join(expired, "ca.pem")))
	options.Roots = roots
	leaf = readCertificate(t, filepath.Join(expired, "server.pem"))
	var invalid x509.CertificateInvalidError
	if _, err := leaf.Verify(options); !errors.As(err, &invalid) || invalid.Reason != x509.Expired {
		t.Fatalf("want expiry failure: %v", err)
	}
}
func TestExistingDirectoryIsNotOverwritten(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "certificates")
	if err := Create(directory, false, time.Now()); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "server-key.pem")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Create(directory, false, time.Now()); err == nil {
		t.Fatal("accepted existing directory")
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != string(before) {
		t.Fatal("existing key changed")
	}
}
