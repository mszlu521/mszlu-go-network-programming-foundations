package main

import (
	"errors"
	"example.com/tasknet/client"
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

func run() error {
	addr := flag.String("addr", "127.0.0.1:19090", "server address")
	text := flag.String("text", "复习网络", "message to echo")
	timeout := flag.Duration("timeout", 2*time.Second, "connect and I/O time budget")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("no positional arguments")
	}
	response, err := client.Exchange(*addr, []byte(*text), *timeout)
	if err != nil {
		var networkError net.Error
		if errors.As(err, &networkError) && networkError.Timeout() {
			fmt.Fprintln(os.Stderr, "TIMEOUT")
		}
		return err
	}
	fmt.Printf("ECHO bytes=%d text=%q\n", len(response), response)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
