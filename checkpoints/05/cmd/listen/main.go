package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

func run() error {
	addr := flag.String("addr", "127.0.0.1:19090", "IPv4 listen address")
	hold := flag.Duration("hold", 20*time.Second, "how long to keep the listener open")
	flag.Parse()
	if flag.NArg() != 0 || *hold <= 0 || *hold > time.Minute {
		return fmt.Errorf("hold must be positive and at most 1m; no positional arguments")
	}
	listener, err := net.Listen("tcp4", *addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer listener.Close()
	fmt.Println("LISTEN", listener.Addr())
	time.Sleep(*hold)
	fmt.Println("CLOSE")
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
