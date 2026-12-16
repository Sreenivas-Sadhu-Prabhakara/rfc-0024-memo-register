package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func gaps(max int, entries []int) ([]int, error) {
	if max < 1 || max > 1000 {
		return nil, fmt.Errorf("invalid range")
	}
	seen := map[int]bool{}
	for _, n := range entries {
		if n < 1 || n > max || seen[n] {
			return nil, fmt.Errorf("invalid entry")
		}
		seen[n] = true
	}
	out := []int{}
	for n := 1; n <= max; n++ {
		if !seen[n] {
			out = append(out, n)
		}
	}
	return out, nil
}
func main() { v, _ := gaps(4, []int{1, 3, 4}); emit(v) }
