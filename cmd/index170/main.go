package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type Entry struct {
	Number int
	Title  string
}

func index(es []Entry) ([]Entry, error) {
	seen := map[int]bool{}
	for _, e := range es {
		if e.Number < 1 || e.Title == "" || seen[e.Number] {
			return nil, fmt.Errorf("invalid entry")
		}
		seen[e.Number] = true
	}
	out := append([]Entry{}, es...)
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out, nil
}
func demo() (any, error) { return index([]Entry{{172, "FTP"}, {170, "RFC list"}, {171, "DTP"}}) }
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
