package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func classify(b byte) string {
	switch {
	case b == 0:
		return "control"
	case b >= 2 && b <= 71:
		return "connection"
	case b == 191:
		return "measurement"
	case b >= 192:
		return "private experimental"
	default:
		return "reserved"
	}
}
func demo() (any, error) {
	return []string{classify(0), classify(71), classify(72), classify(191), classify(192)}, nil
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
