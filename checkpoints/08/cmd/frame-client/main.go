package main

import (
	"bytes"
	"example.com/tasknet/wire"
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

func run() error {
	addr := flag.String("addr", "127.0.0.1:19090", "server address")
	first := flag.String("text", "Go", "first message")
	second := flag.String("second", "网络", "second message")
	flag.Parse()
	if flag.NArg() != 0 || len(*first) > wire.MaxBytes || len(*second) > wire.MaxBytes {
		return fmt.Errorf("send two messages of at most %d bytes", wire.MaxBytes)
	}
	conn, err := net.DialTimeout("tcp4", *addr, 2*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return err
	}
	for index, text := range []string{*first, *second} {
		request := []byte(text)
		if err := wire.Write(conn, request); err != nil {
			return err
		}
		response, err := wire.Read(conn)
		if err != nil {
			return err
		}
		if !bytes.Equal(response, request) {
			return fmt.Errorf("frame %d echo differs", index+1)
		}
		fmt.Printf("FRAME %d bytes=%d text=%q\n", index+1, len(response), response)
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
