package main

import (
	"errors"
	"example.com/tasknet/wire"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

func run() error {
	addr := flag.String("addr", "127.0.0.1:19090", "IPv4 listen address")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("no positional arguments")
	}
	listener, err := net.Listen("tcp4", *addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	fmt.Println("LISTEN", listener.Addr())
	if err := listener.(*net.TCPListener).SetDeadline(time.Now().Add(20 * time.Second)); err != nil {
		return err
	}
	conn, err := listener.Accept()
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return err
	}
	for index := 1; index <= 2; index++ {
		payload, err := wire.Read(conn)
		if errors.Is(err, io.EOF) {
			fmt.Println("END before frame", index)
			return nil
		}
		if err != nil {
			return fmt.Errorf("frame %d: %w", index, err)
		}
		if err := wire.Write(conn, payload); err != nil {
			return fmt.Errorf("frame %d: %w", index, err)
		}
		fmt.Printf("FRAME %d bytes=%d text=%q\n", index, len(payload), payload)
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
