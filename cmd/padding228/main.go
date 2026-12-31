package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func padding(length int64, block int64) (int64, error) {
	if length < 0 || block < 1 || block > 4096 {
		return 0, fmt.Errorf("invalid bounds")
	}
	rem := length % block
	if rem == 0 {
		return 0, nil
	}
	return block - rem, nil
}
func demo() (any, error) { return padding(17, 8) }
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
