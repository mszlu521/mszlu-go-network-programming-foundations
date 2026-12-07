package main

import (
	"example.com/tasknet/echo"
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

func run() error {
	addr := flag.String("addr", "127.0.0.1:19090", "IPv4 listen address")
	count := flag.Int("count", 2, "connections to handle before exit")
	timeout := flag.Duration("timeout", 10*time.Second, "accept and connection deadline")
	flag.Parse()
	if flag.NArg() != 0 || *count < 1 || *count > 16 || *timeout <= 0 || *timeout > time.Minute {
		return fmt.Errorf("use count 1..16 and timeout (0,1m]")
	}
	listener, err := net.Listen("tcp4", *addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer listener.Close()
	fmt.Println("LISTEN", listener.Addr())
	for index := 1; index <= *count; index++ {
		if err := listener.(*net.TCPListener).SetDeadline(time.Now().Add(*timeout)); err != nil {
			return err
		}
		conn, err := listener.Accept()
		if err != nil {
			return fmt.Errorf("accept: %w", err)
		}
		fmt.Println("ACCEPT", index, conn.RemoteAddr())
		size, err := echo.Handle(conn, *timeout)
		if err != nil {
			fmt.Fprintf(os.Stderr, "connection %d: %v\n", index, err)
			continue
		}
		fmt.Println("ECHO", index, size)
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
