package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Entry struct {
	Number       int
	State, Title string
}
type Finding struct {
	Number int
	State  string
}

func audit(start, end int, entries []Entry) ([]Finding, error) {
	if start < 1 || end < start || end-start >= 1000 {
		return nil, fmt.Errorf("invalid range")
	}
	m := map[int]Entry{}
	for _, e := range entries {
		if e.Number < start || e.Number > end {
			return nil, fmt.Errorf("out of range")
		}
		if _, ok := m[e.Number]; ok {
			return nil, fmt.Errorf("duplicate")
		}
		if e.State != "issued" && e.State != "not-issued" {
			return nil, fmt.Errorf("invalid state")
		}
		if (e.State == "issued" && strings.TrimSpace(e.Title) == "") || (e.State == "not-issued" && e.Title != "") {
			return nil, fmt.Errorf("invalid title")
		}
		m[e.Number] = e
	}
	out := []Finding{}
	for offset := 0; offset <= end-start; offset++ {
		n := start + offset
		state := "missing"
		if e, ok := m[n]; ok {
			state = e.State
		}
		out = append(out, Finding{n, state})
	}
	return out, nil
}
func demo() (any, error) {
	return audit(199, 202, []Entry{{199, "issued", "Tablet protocol suggestions"}, {200, "issued", "RFC list"}, {201, "not-issued", ""}, {202, "issued", "ICP deadlock"}})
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
