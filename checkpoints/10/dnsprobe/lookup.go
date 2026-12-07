package dnsprobe

import (
	"context"
	"fmt"
	"net"
	"sort"
	"time"
)

func Resolver(server string) (*net.Resolver, error) {
	if server == "" {
		return net.DefaultResolver, nil
	}
	host, port, err := net.SplitHostPort(server)
	if err != nil || net.ParseIP(host) == nil || port == "" {
		return nil, fmt.Errorf("DNS server must be an IP and port, such as 127.0.0.1:15353")
	}
	return &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		dialer := net.Dialer{}
		return dialer.DialContext(ctx, network, server)
	}}, nil
}
func Lookup(ctx context.Context, resolver *net.Resolver, name string, budget time.Duration) ([]string, error) {
	if name == "" || len(name) > 253 || budget <= 0 || budget > 10*time.Second {
		return nil, fmt.Errorf("use a hostname and budget (0,10s]")
	}
	child, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	addresses, err := resolver.LookupIPAddr(child, name)
	if err != nil {
		return nil, fmt.Errorf("lookup %q: %w", name, err)
	}
	unique := make(map[string]bool)
	for _, address := range addresses {
		value := address.IP.String()
		if address.Zone != "" {
			value += "%" + address.Zone
		}
		unique[value] = true
	}
	result := make([]string, 0, len(unique))
	for value := range unique {
		result = append(result, value)
	}
	sort.Strings(result)
	return result, nil
}
