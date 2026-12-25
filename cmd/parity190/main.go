package main

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
)

func encode(b byte) (byte, error) {
	if b > 127 {
		return 0, fmt.Errorf("not seven-bit")
	}
	if bits.OnesCount8(b)%2 == 1 {
		b |= 128
	}
	return b, nil
}
func decode(b byte) (byte, error) {
	if bits.OnesCount8(b)%2 != 0 {
		return 0, fmt.Errorf("parity error")
	}
	return b & 127, nil
}
func demo() (any, error) { v, e := encode(65); return map[string]any{"input": 65, "encoded": v}, e }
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
