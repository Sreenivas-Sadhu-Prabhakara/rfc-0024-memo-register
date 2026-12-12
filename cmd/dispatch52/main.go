package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

func audit(expected, actual []string) ([]string, error) {
	want := map[string]bool{}
	for _, id := range expected {
		if id == "" || want[id] {
			return nil, fmt.Errorf("invalid roster")
		}
		want[id] = true
	}
	counts := map[string]int{}
	for _, id := range actual {
		counts[id]++
	}
	out := []string{}
	for id := range want {
		if counts[id] != 1 {
			out = append(out, fmt.Sprintf("%s: expected 1, got %d", id, counts[id]))
		}
	}
	for id := range counts {
		if !want[id] {
			out = append(out, id+": unexpected")
		}
	}
	sort.Strings(out)
	return out, nil
}
func main() {
	out, e := audit([]string{"api", "cloud"}, []string{"api", "api", "extra"})
	if e != nil {
		panic(e)
	}
	json.NewEncoder(os.Stdout).Encode(out)
}
