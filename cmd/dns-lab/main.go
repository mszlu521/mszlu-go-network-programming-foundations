package main

import (
	"example.com/tasknet/dnslab"
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

func run() error {
	addr := flag.String("addr", "127.0.0.1:15353", "loopback UDP address")
	hold := flag.Duration("hold", 30*time.Second, "total lifetime")
	flag.Parse()
	endpoint, err := net.ResolveUDPAddr("udp4", *addr)
	if err != nil || endpoint.IP == nil || !endpoint.IP.IsLoopback() {
		return fmt.Errorf("use an IPv4 loopback address")
	}
	if flag.NArg() != 0 || *hold <= 0 || *hold > time.Minute {
		return fmt.Errorf("hold must be (0,1m]")
	}
	conn, err := net.ListenUDP("udp4", endpoint)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetReadDeadline(time.Now().Add(*hold)); err != nil {
		return err
	}
	fmt.Println("LISTEN", conn.LocalAddr())
	buffer := make([]byte, 513)
	for {
		count, peer, err := conn.ReadFromUDP(buffer)
		if err != nil {
			if networkError, ok := err.(net.Error); ok && networkError.Timeout() {
				fmt.Println("DONE")
				return nil
			}
			return err
		}
		response, name, err := dnslab.Reply(buffer[:count])
		if err != nil {
			fmt.Fprintln(os.Stderr, "IGNORE", err)
			continue
		}
		fmt.Println("QUERY", name)
		if response == nil {
			continue
		}
		if err := conn.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
			return err
		}
		written, err := conn.WriteToUDP(response, peer)
		if err != nil {
			return err
		}
		if written != len(response) {
			return fmt.Errorf("short UDP response")
		}
	}
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
