package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Socket struct{ Program, Tag, Polarity uint32 }

func pack(s Socket) (uint32, error) {
	if s.Program > 255 || s.Tag > 127 || s.Polarity > 1 {
		return 0, fmt.Errorf("field overflow")
	}
	return s.Program<<8 | s.Tag<<1 | s.Polarity, nil
}
func unpack(v uint32) (Socket, error) {
	if v>>16 != 0 {
		return Socket{}, fmt.Errorf("upper bits nonzero")
	}
	return Socket{v >> 8, (v >> 1) & 127, v & 1}, nil
}
func demo() (any, error) { v, e := pack(Socket{42, 0, 1}); return v, e }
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
