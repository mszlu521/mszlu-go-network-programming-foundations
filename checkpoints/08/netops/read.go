package netops

import (
	"context"
	"example.com/tasknet/wire"
	"fmt"
	"net"
	"time"
)

// ReadFrame has exclusive ownership of the connection's read side during the call.
// It consumes part of a frame on error; callers must close instead of retrying it.
func ReadFrame(ctx context.Context, conn net.Conn, budget time.Duration) ([]byte, error) {
	if budget <= 0 {
		return nil, fmt.Errorf("read budget must be positive")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	deadline := time.Now().Add(budget)
	if parent, ok := ctx.Deadline(); ok && parent.Before(deadline) {
		deadline = parent
	}
	if err := conn.SetReadDeadline(deadline); err != nil {
		return nil, err
	}
	callbackDone := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		conn.SetReadDeadline(time.Now())
		close(callbackDone)
	})
	payload, readErr := wire.Read(conn)
	// If the callback has started, wait before clearing its deadline.
	if !stop() {
		<-callbackDone
	}
	resetErr := conn.SetReadDeadline(time.Time{})
	if readErr != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("read frame: %w", readErr)
	}
	if resetErr != nil {
		return nil, fmt.Errorf("clear read deadline: %w", resetErr)
	}
	return payload, nil
}
