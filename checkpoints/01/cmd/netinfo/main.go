package main

import (
	"fmt"
	"net/netip"
	"os"
)

func run() error {
	if len(os.Args) != 3 {
		return fmt.Errorf("usage: netinfo LOCAL_CIDR TARGET_IP")
	}
	prefix, err := netip.ParsePrefix(os.Args[1])
	if err != nil || !prefix.Addr().Is4() {
		return fmt.Errorf("use an IPv4 CIDR such as 192.0.2.10/24")
	}
	target, err := netip.ParseAddr(os.Args[2])
	if err != nil || !target.Is4() {
		return fmt.Errorf("use an IPv4 target address")
	}
	fmt.Println("local:", prefix.Addr())
	fmt.Println("network:", prefix.Masked())
	fmt.Println("target:", target)
	fmt.Println("same_prefix:", prefix.Contains(target))
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
