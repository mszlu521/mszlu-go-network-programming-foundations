package dnslab

import (
	"encoding/binary"
	"testing"
)

func question(name byte, qtype uint16) []byte {
	query := make([]byte, 12)
	query[0] = 42
	query[2] = 1
	query[5] = 1
	query = append(query, 1, name, 0, byte(qtype>>8), byte(qtype), 0, 1)
	return query
}
func TestMalformedQueries(t *testing.T) {
	for _, query := range [][]byte{nil, make([]byte, 11), make([]byte, 513), question('a', 16), append(question('a', 1)[:12], 0xc0, 12)} {
		if _, _, err := Reply(query); err == nil {
			t.Fatalf("accepted malformed %v", query)
		}
	}
}
func TestMissingNameReturnsNXDomain(t *testing.T) {
	response, name, err := Reply(question('a', 1))
	if err != nil || name != "a." || binary.BigEndian.Uint16(response[2:4])&15 != 3 || response[0] != 42 {
		t.Fatalf("name=%s response=%v err=%v", name, response, err)
	}
}
