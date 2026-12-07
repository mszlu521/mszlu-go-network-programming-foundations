package httpdemo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"strings"
	"sync/atomic"
	"time"
)

const MaxBodyBytes = 32
const MaxResponseBytes = 256

func Handler(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("X-Service", "tasknet")
	if request.URL.Path != "/echo" {
		http.NotFound(writer, request)
		return
	}
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	request.Body = http.MaxBytesReader(writer, request.Body, MaxBodyBytes)
	data, err := io.ReadAll(request.Body)
	if err != nil {
		var maximum *http.MaxBytesError
		if errors.As(err, &maximum) {
			http.Error(writer, "body too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(writer, "cannot read body", http.StatusBadRequest)
		return
	}
	writer.Header().Set("Content-Type", "application/octet-stream")
	writer.WriteHeader(http.StatusOK)
	// Once headers are sent, a failed write cannot be replaced with a new HTTP status.
	if _, err := writer.Write(data); err != nil {
		return
	}
}
func NewClient() (*http.Client, *http.Transport) {
	transport := &http.Transport{Proxy: nil, DialContext: (&net.Dialer{Timeout: time.Second}).DialContext, DisableCompression: true, MaxIdleConns: 1, MaxIdleConnsPerHost: 1, MaxConnsPerHost: 1, IdleConnTimeout: 30 * time.Second, ResponseHeaderTimeout: time.Second}
	client := &http.Client{Transport: transport, Timeout: 2 * time.Second, CheckRedirect: func(request *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
	return client, transport
}

type Result struct {
	Status  int
	Body    []byte
	Reused  bool
	Service string
}

func Fetch(ctx context.Context, client *http.Client, method, url, text string, closeConnection bool) (Result, error) {
	request, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(text))
	if err != nil {
		return Result{}, err
	}
	request.Close = closeConnection
	request.Header.Set("Content-Type", "text/plain; charset=utf-8")
	var reused atomic.Bool
	trace := &httptrace.ClientTrace{GotConn: func(info httptrace.GotConnInfo) { reused.Store(info.Reused) }}
	request = request.WithContext(httptrace.WithClientTrace(request.Context(), trace))
	response, err := client.Do(request)
	if err != nil {
		return Result{}, fmt.Errorf("HTTP request: %w", err)
	}
	result := Result{Status: response.StatusCode, Reused: reused.Load(), Service: response.Header.Get("X-Service")}
	body, readErr := io.ReadAll(io.LimitReader(response.Body, MaxResponseBytes+1))
	closeErr := response.Body.Close()
	if readErr != nil {
		return result, fmt.Errorf("read response: %w", readErr)
	}
	if len(body) > MaxResponseBytes {
		return result, fmt.Errorf("response exceeds %d bytes", MaxResponseBytes)
	}
	if closeErr != nil {
		return result, fmt.Errorf("close response: %w", closeErr)
	}
	result.Body = body
	return result, nil
}
