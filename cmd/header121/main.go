package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Header struct {
	Opcode byte
	Bits   uint16
}

func parse(b []byte) (Header, error) {
	if len(b) != 3 {
		return Header{}, fmt.Errorf("exactly three header bytes required")
	}
	if b[0] > 3 {
		return Header{}, fmt.Errorf("unknown opcode")
	}
	h := Header{b[0], uint16(b[1])<<8 | uint16(b[2])}
	if h.Opcode == 0 {
		h.Bits = 0
	}
	return h, nil
}
func main() { h, _ := parse([]byte{1, 0, 24}); emit(h) }
