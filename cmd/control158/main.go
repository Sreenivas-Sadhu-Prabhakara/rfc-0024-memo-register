package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func classify(b byte) string {
	if b < 128 {
		return "ASCII data"
	}
	m := map[byte]string{0x80: "synchronize", 0x81: "break", 0x82: "no-op", 0x83: "do not echo", 0x84: "you echo", 0x85: "hide input", 0xa0: "ASCII type", 0xa1: "transparency type", 0xa2: "EBCDIC type", 0xa3: "special string begin", 0xa4: "special string end"}
	if s, ok := m[b]; ok {
		return s
	}
	return "unassigned in RFC 158"
}
func demo() (any, error) {
	return []string{classify(65), classify(0x82), classify(0x85), classify(0xff)}, nil
}
func main() {
	v, e := demo()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	if e = json.NewEncoder(os.Stdout).Encode(v); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
