package main

import (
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
		return fmt.Errorf("accept: %w", err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(conn, 33))
	if err != nil {
		return fmt.Errorf("read: %w", err)
	}
	if len(data) > 32 {
		return fmt.Errorf("message exceeds 32 bytes")
	}
	fmt.Printf("server bytes=%d text=%q\n", len(data), data)
	reply := fmt.Sprintf("ACK %d\n", len(data))
	written, err := io.WriteString(conn, reply)
	if err != nil {
		return err
	}
	if written != len(reply) {
		return io.ErrShortWrite
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
