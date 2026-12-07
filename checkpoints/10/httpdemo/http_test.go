package httpdemo

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStatusAndBodyLimits(t *testing.T) {
	for _, test := range []struct {
		method, path, body string
		status             int
		want               string
	}{{"POST", "/echo", "Go网络", 200, "Go网络"}, {"POST", "/echo", "", 200, ""}, {"POST", "/echo", strings.Repeat("x", 32), 200, strings.Repeat("x", 32)}, {"POST", "/echo", strings.Repeat("x", 33), 413, "body too large\n"}, {"GET", "/echo", "", 405, "method not allowed\n"}, {"POST", "/missing", "", 404, "404 page not found\n"}} {
		request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
		response := httptest.NewRecorder()
		Handler(response, request)
		if response.Code != test.status || response.Body.String() != test.want {
			t.Fatalf("got %d %q", response.Code, response.Body.String())
		}
		if test.status == 405 && response.Header().Get("Allow") != "POST" {
			t.Fatal("missing Allow")
		}
	}
}
func TestRealConnectionReuseAndClose(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(Handler))
	defer server.Close()
	for _, closeConnection := range []bool{false, true} {
		client, transport := NewClient()
		for index := 0; index < 2; index++ {
			result, err := Fetch(context.Background(), client, "POST", server.URL+"/echo", "Go网络", closeConnection)
			if err != nil || result.Status != 200 || string(result.Body) != "Go网络" || result.Reused != (index == 1 && !closeConnection) {
				t.Fatalf("result=%+v err=%v", result, err)
			}
		}
		transport.CloseIdleConnections()
	}
}
func TestHTTPErrorIsResponseNotTransportFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(Handler))
	defer server.Close()
	client, transport := NewClient()
	defer transport.CloseIdleConnections()
	result, err := Fetch(context.Background(), client, "GET", server.URL+"/echo", "", false)
	if err != nil || result.Status != 405 || string(result.Body) != "method not allowed\n" {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}
func TestOversizedAndTruncatedResponse(t *testing.T) {
	for _, truncated := range []bool{false, true} {
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			if truncated {
				writer.Header().Set("Content-Length", "10")
				io.WriteString(writer, "Go")
				return
			}
			io.WriteString(writer, strings.Repeat("x", MaxResponseBytes+1))
		}))
		client, transport := NewClient()
		_, err := Fetch(context.Background(), client, "GET", server.URL, "", false)
		transport.CloseIdleConnections()
		server.Close()
		if err == nil {
			t.Fatalf("accepted invalid response truncated=%v", truncated)
		}
	}
}
func TestRequestContextCancellation(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) { close(started); <-request.Context().Done() }))
	defer server.Close()
	client, transport := NewClient()
	defer transport.CloseIdleConnections()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := Fetch(ctx, client, "GET", server.URL, "", false); done <- err }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("handler not reached")
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("canceled request succeeded")
		}
	case <-time.After(time.Second):
		t.Fatal("request did not stop")
	}
}
