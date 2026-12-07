package echo

import (
	"fmt"
	"io"
	"net"
	"time"
)

const MaxBytes = 32

func WriteAll(writer io.Writer, data []byte) error {
	for len(data) > 0 {
		written, err := writer.Write(data)
		if written < 0 || written > len(data) {
			return fmt.Errorf("writer returned invalid byte count")
		}
		data = data[written:]
		if err != nil {
			return err
		}
		if written == 0 {
			return io.ErrNoProgress
		}
	}
	return nil
}
func Handle(conn net.Conn, timeout time.Duration) (int, error) {
	defer conn.Close()
	if timeout <= 0 {
		return 0, fmt.Errorf("timeout must be positive")
	}
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return 0, err
	}
	data, err := io.ReadAll(io.LimitReader(conn, MaxBytes+1))
	if err != nil {
		return 0, fmt.Errorf("read: %w", err)
	}
	if len(data) > MaxBytes {
		return 0, fmt.Errorf("message exceeds %d bytes", MaxBytes)
	}
	if err := WriteAll(conn, data); err != nil {
		return 0, fmt.Errorf("write response: %w", err)
	}
	return len(data), nil
}
