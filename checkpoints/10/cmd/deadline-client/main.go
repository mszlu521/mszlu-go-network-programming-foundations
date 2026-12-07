package main

import (
	"context"
	"errors"
	"example.com/tasknet/netops"
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

func run() error {
	addr := flag.String("addr", "127.0.0.1:19090", "server address")
	timeout := flag.Duration("timeout", 2*time.Second, "read frame budget")
	cancelAfter := flag.Duration("cancel-after", 0, "cancel context after connecting; 0 disables")
	flag.Parse()
	if flag.NArg() != 0 || *timeout <= 0 || *timeout > 10*time.Second || *cancelAfter < 0 || *cancelAfter > 10*time.Second {
		return fmt.Errorf("timeout must be (0,10s]; cancel-after must be [0,10s]")
	}
	conn, err := net.DialTimeout("tcp4", *addr, 2*time.Second)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer conn.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if *cancelAfter > 0 {
		timer := time.AfterFunc(*cancelAfter, cancel)
		defer timer.Stop()
	}
	payload, err := netops.ReadFrame(ctx, conn, *timeout)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return fmt.Errorf("CANCELED: %w", err)
		}
		var networkError net.Error
		if errors.As(err, &networkError) && networkError.Timeout() {
			return fmt.Errorf("TIMEOUT: %w", err)
		}
		return err
	}
	fmt.Printf("FRAME bytes=%d text=%q\n", len(payload), payload)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
