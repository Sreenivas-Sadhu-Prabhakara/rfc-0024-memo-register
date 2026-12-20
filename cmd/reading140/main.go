package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func missing(required, read []int) ([]int, error) {
	seen := map[int]bool{}
	for _, n := range read {
		if n <= 0 {
			return nil, fmt.Errorf("invalid reading")
		}
		seen[n] = true
	}
	used := map[int]bool{}
	out := []int{}
	for _, n := range required {
		if n <= 0 || used[n] {
			return nil, fmt.Errorf("invalid requirement")
		}
		used[n] = true
		if !seen[n] {
			out = append(out, n)
		}
	}
	return out, nil
}
func demo() (any, error) { return missing([]int{137, 139, 114}, []int{137}) }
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
