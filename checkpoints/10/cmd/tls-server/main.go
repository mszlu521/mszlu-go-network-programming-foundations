package main

import (
	"context"
	"crypto/tls"
	"example.com/tasknet/wire"
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

func run() error {
	addr := flag.String("addr", "127.0.0.1:19091", "IPv4 listen address")
	directory := flag.String("cert-dir", "tls-certs", "certificate directory")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("no positional arguments")
	}
	pair, err := tls.LoadX509KeyPair(filepath.Join(*directory, "server.pem"), filepath.Join(*directory, "server-key.pem"))
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", *addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	fmt.Println("LISTEN", listener.Addr())
	if err := listener.(*net.TCPListener).SetDeadline(time.Now().Add(30 * time.Second)); err != nil {
		return err
	}
	raw, err := listener.Accept()
	if err != nil {
		return err
	}
	conn := tls.Server(raw, &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13})
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		return err
	}
	if err := conn.HandshakeContext(context.Background()); err != nil {
		return fmt.Errorf("handshake: %w", err)
	}
	payload, err := wire.Read(conn)
	if err != nil {
		return err
	}
	if err := wire.Write(conn, payload); err != nil {
		return err
	}
	fmt.Printf("TLS version=1.3 bytes=%d text=%q\n", len(payload), payload)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
