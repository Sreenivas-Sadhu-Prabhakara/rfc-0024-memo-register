package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// decode uses a modern two-byte byte-count prefix, not an RFC-defined format.
func decode(r io.Reader) ([][]byte, error) {
	out := [][]byte{}
	for {
		var h [2]byte
		n, e := io.ReadFull(r, h[:])
		if e == io.EOF && n == 0 {
			return out, nil
		}
		if e != nil {
			return nil, fmt.Errorf("truncated header: %w", e)
		}
		size := int(binary.BigEndian.Uint16(h[:]))
		if size > 1024 {
			return nil, fmt.Errorf("frame exceeds 1024 bytes")
		}
		b := make([]byte, size)
		if _, e = io.ReadFull(r, b); e != nil {
			return nil, fmt.Errorf("truncated payload: %w", e)
		}
		out = append(out, b)
	}
}
func main() {
	v, e := decode(os.Stdin)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	json.NewEncoder(os.Stdout).Encode(v)
}
