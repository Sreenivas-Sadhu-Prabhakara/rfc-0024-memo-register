package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Entry struct {
	Number    int
	Title     string
	NotIssued bool
}

func gaps(first, last int, entries []Entry) ([]int, error) {
	if first < 1 || last < first || last-first > 999 {
		return nil, fmt.Errorf("invalid range")
	}
	seen := map[int]bool{}
	for _, e := range entries {
		if e.Number < first || e.Number > last || seen[e.Number] || e.NotIssued && e.Title != "" || !e.NotIssued && e.Title == "" {
			return nil, fmt.Errorf("invalid entry")
		}
		seen[e.Number] = true
	}
	out := []int{}
	for n := first; n <= last; n++ {
		if !seen[n] {
			out = append(out, n)
		}
	}
	return out, nil
}
func demo() (any, error) {
	return gaps(159, 162, []Entry{{159, "", true}, {160, "RFC brief list", false}, {162, "NETBUGGER3", false}})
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
