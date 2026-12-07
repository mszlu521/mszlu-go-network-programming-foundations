package main

import (
	"example.com/tasknet/localcert"
	"flag"
	"fmt"
	"os"
	"time"
)

func run() error {
	directory := flag.String("dir", "tls-certs", "new directory for certificates")
	expired := flag.Bool("expired", false, "create an already-expired server certificate")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("no positional arguments")
	}
	if err := localcert.Create(*directory, *expired, time.Now()); err != nil {
		return err
	}
	fmt.Println("CREATED", *directory)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
