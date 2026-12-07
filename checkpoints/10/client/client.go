package client

import (
	"bytes"
	"example.com/tasknet/echo"
	"fmt"
	"io"
	"net"
	"time"
)

func Exchange(addr string, message []byte, timeout time.Duration) ([]byte, error) {
	if len(message) > echo.MaxBytes || timeout <= 0 || timeout > time.Minute {
		return nil, fmt.Errorf("use at most %d bytes and timeout (0,1m]", echo.MaxBytes)
	}
	conn, err := net.DialTimeout("tcp4", addr, timeout)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return nil, err
	}
	if err := echo.WriteAll(conn, message); err != nil {
		return nil, fmt.Errorf("send: %w", err)
	}
	if err := conn.(*net.TCPConn).CloseWrite(); err != nil {
		return nil, fmt.Errorf("finish request: %w", err)
	}
	response, err := io.ReadAll(io.LimitReader(conn, echo.MaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if len(response) > echo.MaxBytes {
		return nil, fmt.Errorf("response exceeds %d bytes", echo.MaxBytes)
	}
	if !bytes.Equal(response, message) {
		return nil, fmt.Errorf("incomplete or different echo: sent %d bytes, received %d", len(message), len(response))
	}
	return response, nil
}
