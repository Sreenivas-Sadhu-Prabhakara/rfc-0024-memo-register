package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
)

func micros(version string, ticks int64) (int64, error) {
	unit := int64(0)
	switch version {
	case "old":
		unit = 100
	case "new":
		unit = 800
	default:
		return 0, fmt.Errorf("unknown version")
	}
	if ticks < 0 || ticks > math.MaxInt64/unit {
		return 0, fmt.Errorf("out of range")
	}
	return ticks * unit, nil
}
func demo() (any, error) { return micros("new", 5) }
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
