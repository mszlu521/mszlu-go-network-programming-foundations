package wire

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

type fragmentReader struct {
	source *bytes.Reader
	size   int
}

func (reader fragmentReader) Read(target []byte) (int, error) {
	if len(target) > reader.size {
		target = target[:reader.size]
	}
	return reader.source.Read(target)
}

type shortWriter struct{ target bytes.Buffer }

func (writer *shortWriter) Write(data []byte) (int, error) {
	if len(data) > 1 {
		data = data[:1]
	}
	return writer.target.Write(data)
}
func TestFramesAcrossReadBoundaries(t *testing.T) {
	var encoded bytes.Buffer
	for _, text := range []string{"Go", "网络", ""} {
		if err := Write(&encoded, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	for _, size := range []int{1, 2, 3, 100} {
		source := fragmentReader{bytes.NewReader(encoded.Bytes()), size}
		for _, want := range []string{"Go", "网络", ""} {
			got, err := Read(source)
			if err != nil || string(got) != want {
				t.Fatalf("size=%d got=%q err=%v", size, got, err)
			}
		}
		if _, err := Read(source); !errors.Is(err, io.EOF) {
			t.Fatalf("want clean EOF, got %v", err)
		}
	}
}
func TestTruncatedAndOversizedFrames(t *testing.T) {
	for _, input := range [][]byte{{0}, {0, 0, 0}, {0, 0, 0, 2}, {0, 0, 0, 2, 'G'}} {
		if _, err := Read(bytes.NewReader(input)); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("input=%v err=%v", input, err)
		}
	}
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], MaxBytes+1)
	if _, err := Read(bytes.NewReader(header[:])); err == nil {
		t.Fatal("accepted oversized header")
	}
	var encoded bytes.Buffer
	if err := Write(&encoded, make([]byte, MaxBytes+1)); err == nil || encoded.Len() != 0 {
		t.Fatal("oversized write changed output")
	}
	if err := Write(&encoded, make([]byte, MaxBytes)); err != nil {
		t.Fatal(err)
	}
	got, err := Read(&encoded)
	if err != nil || len(got) != MaxBytes {
		t.Fatalf("max frame: %v", err)
	}
}
func TestShortWrites(t *testing.T) {
	var target shortWriter
	if err := Write(&target, []byte("网络")); err != nil {
		t.Fatal(err)
	}
	got, err := Read(&target.target)
	if err != nil || string(got) != "网络" {
		t.Fatalf("got=%q err=%v", got, err)
	}
}
