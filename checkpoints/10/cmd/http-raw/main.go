package main

import (
	"example.com/tasknet/echo"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"
)

func run() error {
	addr := flag.String("addr", "127.0.0.1:19092", "server address")
	flag.Parse()
	if flag.NArg() != 0 || strings.ContainsAny(*addr, "\r\n") {
		return fmt.Errorf("use a single address without line breaks")
	}
	conn, err := net.DialTimeout("tcp4", *addr, 2*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return err
	}
	body := "Go网络"
	request := fmt.Sprintf("POST /echo HTTP/1.1\r\nHost: %s\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", *addr, len(body), body)
	fmt.Println("REQUEST")
	fmt.Println(request)
	if err := echo.WriteAll(conn, []byte(request)); err != nil {
		return err
	}
	response, err := io.ReadAll(io.LimitReader(conn, 2049))
	if err != nil {
		return err
	}
	if len(response) > 2048 {
		return fmt.Errorf("raw response exceeds 2048 bytes")
	}
	fmt.Println("RESPONSE")
	fmt.Println(string(response))
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
