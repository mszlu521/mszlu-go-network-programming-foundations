package wire

import (
	"encoding/binary"
	"example.com/tasknet/echo"
	"fmt"
	"io"
)

const MaxBytes = 32

func Write(writer io.Writer, payload []byte) error {
	if len(payload) > MaxBytes {
		return fmt.Errorf("frame exceeds %d bytes", MaxBytes)
	}
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(payload)))
	if err := echo.WriteAll(writer, header[:]); err != nil {
		return fmt.Errorf("write header: %w", err)
	}
	if err := echo.WriteAll(writer, payload); err != nil {
		return fmt.Errorf("write payload: %w", err)
	}
	return nil
}
func Read(reader io.Reader) ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	size := binary.BigEndian.Uint32(header[:])
	if size > MaxBytes {
		return nil, fmt.Errorf("frame exceeds %d bytes", MaxBytes)
	}
	payload := make([]byte, int(size))
	if _, err := io.ReadFull(reader, payload); err != nil {
		// EOF after a complete header is still an incomplete frame.
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, fmt.Errorf("read payload: %w", err)
	}
	return payload, nil
}
