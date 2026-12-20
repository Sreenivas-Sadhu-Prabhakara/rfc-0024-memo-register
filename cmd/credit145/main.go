package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Budget struct {
	Messages int
	Bits     int
}

func (b *Budget) Consume(bits int) error {
	if bits <= 0 || b.Messages <= 0 || bits > b.Bits {
		return fmt.Errorf("insufficient credit")
	}
	b.Messages--
	b.Bits -= bits
	return nil
}
func demo() (any, error) { b := Budget{1, 32}; e := b.Consume(32); return b, e }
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
