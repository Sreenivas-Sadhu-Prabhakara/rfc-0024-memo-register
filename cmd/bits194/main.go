package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Value struct {
	Type   string
	Length int
	Bits   string
}

func concat(a, b string) (Value, error) {
	if len(a) > 256 || len(b) > 256-len(a) {
		return Value{}, fmt.Errorf("too long")
	}
	for _, s := range []string{a, b} {
		for _, c := range s {
			if c != '0' && c != '1' {
				return Value{}, fmt.Errorf("invalid bit")
			}
		}
	}
	return Value{"B", len(a) + len(b), a + b}, nil
}
func demo() (any, error) { return concat("1010", "0011") }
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
