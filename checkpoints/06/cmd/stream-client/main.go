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
	addr := flag.String("addr", "127.0.0.1:19090", "server address")
	halfClose := flag.Bool("half-close", true, "finish writing before reading")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("no positional arguments")
	}
	conn, err := net.DialTimeout("tcp4", *addr, 2*time.Second)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return err
	}
	total := 0
	for _, part := range []string{"Go", "网络"} {
		n, err := io.WriteString(conn, part)
		total += n
		if err != nil {
			return err
		}
		if n != len(part) {
			return io.ErrShortWrite
		}
	}
	fmt.Println("client sent_bytes:", total)
	if *halfClose {
		if err := conn.(*net.TCPConn).CloseWrite(); err != nil {
			return err
		}
	}
	response, err := io.ReadAll(io.LimitReader(conn, 33))
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if len(response) > 32 {
		return fmt.Errorf("response exceeds 32 bytes")
	}
	fmt.Printf("client received: %q\n", response)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
