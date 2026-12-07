package dnslab

import (
	"encoding/binary"
	"fmt"
	"strings"
)

// Reply implements only uncompressed, single-question IN A/AAAA queries.
// It is a local teaching responder, not a recursive or production DNS server.
func Reply(query []byte) ([]byte, string, error) {
	if len(query) < 12 || len(query) > 512 {
		return nil, "", fmt.Errorf("invalid DNS query size")
	}
	flags := binary.BigEndian.Uint16(query[2:4])
	if flags&0xf800 != 0 || binary.BigEndian.Uint16(query[4:6]) != 1 {
		return nil, "", fmt.Errorf("expected one standard query")
	}
	cursor := 12
	labels := []string{}
	for {
		if cursor >= len(query) {
			return nil, "", fmt.Errorf("truncated name")
		}
		size := int(query[cursor])
		cursor++
		if size == 0 {
			break
		}
		if size > 63 || cursor+size > len(query) {
			return nil, "", fmt.Errorf("unsupported or truncated label")
		}
		labels = append(labels, string(query[cursor:cursor+size]))
		cursor += size
		if cursor-12 > 255 {
			return nil, "", fmt.Errorf("name too long")
		}
	}
	if cursor+4 > len(query) {
		return nil, "", fmt.Errorf("truncated question")
	}
	qtype := binary.BigEndian.Uint16(query[cursor : cursor+2])
	class := binary.BigEndian.Uint16(query[cursor+2 : cursor+4])
	cursor += 4
	if class != 1 || (qtype != 1 && qtype != 28) {
		return nil, "", fmt.Errorf("only IN A/AAAA queries are supported")
	}
	name := strings.ToLower(strings.Join(labels, ".")) + "."
	if name == "silent.tasknet.test." {
		return nil, name, nil
	}
	answer := append([]byte(nil), query[:cursor]...)
	// QR=1, AA=1, RD copied from query; RA=0 (no recursion offered).
	binary.BigEndian.PutUint16(answer[2:4], 0x8400|(flags&0x0100))
	for offset := 6; offset < 12; offset += 2 {
		binary.BigEndian.PutUint16(answer[offset:offset+2], 0)
	}
	if name != "tasknet.test." {
		binary.BigEndian.PutUint16(answer[2:4], 0x8403|(flags&0x0100))
		return answer, name, nil
	}
	if qtype == 28 {
		return answer, name, nil
	}
	binary.BigEndian.PutUint16(answer[6:8], 1)
	// Compressed owner name points back to the question; TTL is 30 seconds.
	answer = append(answer, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 30, 0, 4, 192, 0, 2, 10)
	return answer, name, nil
}
