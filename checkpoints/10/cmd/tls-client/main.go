package main

import (
	"context"
	"example.com/tasknet/secure"
	"flag"
	"fmt"
	"os"
)

func run() error {
	address := flag.String("addr", "127.0.0.1:19091", "server TCP address")
	name := flag.String("name", "tasknet.test", "certificate DNS name")
	ca := flag.String("ca", "tls-certs/ca.pem", "trusted local CA PEM")
	text := flag.String("text", "Go网络", "message to echo")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("no positional arguments")
	}
	response, err := secure.Exchange(context.Background(), *address, *name, *ca, []byte(*text))
	if err != nil {
		return err
	}
	fmt.Printf("TLS version=1.3 bytes=%d text=%q\n", len(response), response)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
