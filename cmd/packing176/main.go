package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Packing struct{ Groups, Filler int64 }

func packing(bits, width int64) (Packing, error) {
	if bits < 0 || bits > 1000000000 || width < 1 || width > 255 {
		return Packing{}, fmt.Errorf("invalid dimensions")
	}
	groups := bits / width
	if bits%width != 0 {
		groups++
	}
	return Packing{groups, groups*width - bits}, nil
}
func demo() (any, error) { return packing(100, 8) }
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
