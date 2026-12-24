package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var mapping = map[byte]byte{'^': 0x71, '[': 0xad, ']': 0xbd, '{': 0x8b, '}': 0x9b}

func encode(s string) ([]byte, error) {
	out := []byte{}
	for _, b := range []byte(s) {
		v, ok := mapping[b]
		if !ok {
			return nil, fmt.Errorf("unsupported character")
		}
		out = append(out, v)
	}
	return out, nil
}
func decode(bs []byte) (string, error) {
	rev := map[byte]byte{}
	for a, b := range mapping {
		rev[b] = a
	}
	out := []byte{}
	for _, b := range bs {
		v, ok := rev[b]
		if !ok {
			return "", fmt.Errorf("unsupported code")
		}
		out = append(out, v)
	}
	return string(out), nil
}
func demo() (any, error) { v, e := encode("[{}]"); return fmt.Sprintf("%x", v), e }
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
