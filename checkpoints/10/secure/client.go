package secure

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"example.com/tasknet/wire"
	"fmt"
	"net"
	"os"
	"time"
)

func Exchange(ctx context.Context, address, name, caFile string, message []byte) ([]byte, error) {
	if len(message) > wire.MaxBytes {
		return nil, fmt.Errorf("message exceeds %d bytes", wire.MaxBytes)
	}
	caPEM, err := os.ReadFile(caFile)
	if err != nil {
		return nil, fmt.Errorf("read CA: %w", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		return nil, fmt.Errorf("CA file contains no usable certificate")
	}
	config := &tls.Config{RootCAs: roots, ServerName: name, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13}
	child, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	dialer := tls.Dialer{NetDialer: &net.Dialer{}, Config: config}
	conn, err := dialer.DialContext(child, "tcp4", address)
	if err != nil {
		return nil, fmt.Errorf("TLS connect: %w", err)
	}
	defer conn.Close()
	// The handshake context does not set deadlines for subsequent stream I/O.
	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return nil, err
	}
	if err := wire.Write(conn, message); err != nil {
		return nil, err
	}
	response, err := wire.Read(conn)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(response, message) {
		return nil, fmt.Errorf("TLS echo differs")
	}
	return response, nil
}
