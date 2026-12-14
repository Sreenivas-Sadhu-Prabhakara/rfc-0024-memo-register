package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func sockets(b []byte) (uint32, uint32, error) {
	if len(b) != 4 {
		return 0, 0, fmt.Errorf("require four bytes")
	}
	n := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	if n%2 != 0 {
		return 0, 0, fmt.Errorf("require even receive socket")
	}
	return n, n + 1, nil
}
func main() { a, b, _ := sockets([]byte{0, 0, 0, 2}); emit([]uint32{a, b}) }
