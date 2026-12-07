package main

import (
	"context"
	"errors"
	"example.com/tasknet/dnsprobe"
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

func run() error {
	server := flag.String("dns", "", "optional DNS server IP:port")
	budget := flag.Duration("timeout", 2*time.Second, "lookup budget")
	flag.Parse()
	if flag.NArg() != 1 {
		return fmt.Errorf("usage: dns-client [-dns IP:port] [-timeout 2s] HOSTNAME")
	}
	resolver, err := dnsprobe.Resolver(*server)
	if err != nil {
		return err
	}
	addresses, err := dnsprobe.Lookup(context.Background(), resolver, flag.Arg(0), *budget)
	if err != nil {
		var dnsError *net.DNSError
		if errors.As(err, &dnsError) {
			if dnsError.IsNotFound {
				return fmt.Errorf("NOT_FOUND: %w", err)
			}
			if dnsError.IsTimeout {
				return fmt.Errorf("TIMEOUT: %w", err)
			}
		}
		return err
	}
	fmt.Println("NAME", flag.Arg(0))
	for _, address := range addresses {
		fmt.Println("IP", address)
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
