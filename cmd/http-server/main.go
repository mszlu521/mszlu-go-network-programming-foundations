package main

import (
	"context"
	"errors"
	"example.com/tasknet/httpdemo"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"
)

func run() error {
	addr := flag.String("addr", "127.0.0.1:19092", "IPv4 listen address")
	hold := flag.Duration("hold", 30*time.Second, "total server lifetime")
	flag.Parse()
	if flag.NArg() != 0 || *hold <= 0 || *hold > time.Minute {
		return fmt.Errorf("hold must be (0,1m]")
	}
	listener, err := net.Listen("tcp4", *addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	server := &http.Server{Handler: http.HandlerFunc(httpdemo.Handler), ReadHeaderTimeout: time.Second, ReadTimeout: 2 * time.Second, WriteTimeout: 2 * time.Second, IdleTimeout: 5 * time.Second, MaxHeaderBytes: 4096}
	fmt.Println("LISTEN", listener.Addr())
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	timer := time.NewTimer(*hold)
	defer timer.Stop()
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-timer.C:
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		server.Close()
		return err
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	fmt.Println("DONE")
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
