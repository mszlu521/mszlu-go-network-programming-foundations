package netops

import (
	"context"
	"errors"
	"example.com/tasknet/wire"
	"net"
	"testing"
	"time"
)

func TestReadDeadline(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	_, err := ReadFrame(context.Background(), client, 20*time.Millisecond)
	var networkError net.Error
	if !errors.As(err, &networkError) || !networkError.Timeout() {
		t.Fatalf("expected timeout, got %v", err)
	}
}
func TestCancelInterruptsBlockedRead(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := ReadFrame(ctx, client, 5*time.Second); done <- err }()
	// ReadFrame must have consumed the header before this write can finish.
	if err := server.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := server.Write([]byte{0, 0, 0, 2}); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v", err)
		}
	case <-time.After(time.Second):
		client.Close()
		t.Fatal("cancel did not unblock body read")
	}
}
func TestParentDeadlineAndAlreadyCanceled(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ReadFrame(ctx, client, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer stop()
	_, err := ReadFrame(ctx, client, 5*time.Second)
	// Socket and context timers may fire in either order. Both are a deadline failure.
	var networkError net.Error
	if !errors.Is(err, context.DeadlineExceeded) && !(errors.As(err, &networkError) && networkError.Timeout()) {
		t.Fatalf("got %v", err)
	}
}
func TestSuccessfulReadClearsDeadline(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	done := make(chan error, 1)
	go func() {
		if err := wire.Write(server, []byte("Go")); err != nil {
			done <- err
			return
		}
		time.Sleep(300 * time.Millisecond)
		done <- wire.Write(server, []byte("网络"))
	}()
	got, err := ReadFrame(context.Background(), client, 200*time.Millisecond)
	if err != nil || string(got) != "Go" {
		t.Fatalf("got=%q err=%v", got, err)
	}
	// A stale 200ms deadline would break this second read.
	got, err = wire.Read(client)
	if err != nil || string(got) != "网络" {
		t.Fatalf("got=%q err=%v", got, err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
