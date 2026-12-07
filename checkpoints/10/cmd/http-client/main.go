package main

import (
	"context"
	"example.com/tasknet/httpdemo"
	"flag"
	"fmt"
	"os"
)

func run() error {
	address := flag.String("addr", "127.0.0.1:19092", "server address")
	method := flag.String("method", "POST", "HTTP method")
	path := flag.String("path", "/echo", "request path")
	text := flag.String("text", "Go网络", "request text")
	count := flag.Int("count", 2, "number of requests")
	closeConnection := flag.Bool("close", false, "close connection after every response")
	flag.Parse()
	if flag.NArg() != 0 || *count < 1 || *count > 3 || (*path != "/echo" && *path != "/missing") {
		return fmt.Errorf("use count 1..3 and path /echo or /missing")
	}
	client, transport := httpdemo.NewClient()
	defer transport.CloseIdleConnections()
	var statusError error
	for index := 1; index <= *count; index++ {
		result, err := httpdemo.Fetch(context.Background(), client, *method, "http://"+*address+*path, *text, *closeConnection)
		if err != nil {
			return err
		}
		fmt.Printf("HTTP %d status=%d reused=%t service=%q body=%q\n", index, result.Status, result.Reused, result.Service, result.Body)
		if result.Status >= 400 {
			statusError = fmt.Errorf("HTTP status %d", result.Status)
		}
	}
	return statusError
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
