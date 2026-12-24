package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Budget struct{ Needed, Surplus, Shortage int }

func budget(produced, recipients, reserve int) (Budget, error) {
	for _, v := range []int{produced, recipients, reserve} {
		if v < 0 || v > 1000000 {
			return Budget{}, fmt.Errorf("invalid count")
		}
	}
	needed := recipients + reserve
	b := Budget{Needed: needed}
	if produced >= needed {
		b.Surplus = produced - needed
	} else {
		b.Shortage = needed - produced
	}
	return b, nil
}
func demo() (any, error) { return budget(100, 80, 20) }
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
