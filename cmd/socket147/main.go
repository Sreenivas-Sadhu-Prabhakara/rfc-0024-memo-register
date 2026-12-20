package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Socket struct{ Home, User, Plug, Polarity uint32 }

func pack(s Socket) (uint32, error) {
	if s.Home > 255 || s.User > 65535 || s.Plug > 127 || s.Polarity > 1 {
		return 0, fmt.Errorf("field overflow")
	}
	return s.Home<<24 | s.User<<8 | s.Plug<<1 | s.Polarity, nil
}
func unpack(v uint32) Socket { return Socket{v >> 24, (v >> 8) & 65535, (v >> 1) & 127, v & 1} }
func demo() (any, error) {
	v, e := pack(Socket{10, 0, 0, 1})
	return map[string]any{"packed": v, "decoded": unpack(v)}, e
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
