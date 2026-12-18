package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Return struct {
	All         bool
	Numerator   uint8
	Denominator int
}

func decode(b byte) Return {
	if b&128 != 0 {
		return Return{All: true}
	}
	return Return{Numerator: b, Denominator: 128}
}

func demo() (any, error) { return []Return{decode(0), decode(127), decode(128), decode(255)}, nil }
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
