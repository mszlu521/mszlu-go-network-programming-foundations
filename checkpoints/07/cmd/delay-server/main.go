package main

import (
	"example.com/tasknet/wire"
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

func run() error {
	addr := flag.String("addr", "127.0.0.1:19090", "IPv4 listen address")
	delay := flag.Duration("delay", time.Second, "delay before sending a frame")
	flag.Parse()
	if flag.NArg() != 0 || *delay < 0 || *delay > 5*time.Second {
		return fmt.Errorf("delay must be between 0 and 5s")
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
	if err := conn.SetWriteDeadline(time.Now().Add(6 * time.Second)); err != nil {
		return err
	}
	time.Sleep(*delay)
	if err := wire.Write(conn, []byte("Go网络")); err != nil {
		return err
	}
	fmt.Println("SENT bytes=8")
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
