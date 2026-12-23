package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type Endpoint struct {
	ID                   string
	Implemented, Planned []string
}

func compatible(es []Endpoint, feature string) ([]string, error) {
	if feature == "" {
		return nil, fmt.Errorf("empty feature")
	}
	ids := map[string]bool{}
	out := []string{}
	for _, e := range es {
		if e.ID == "" || ids[e.ID] {
			return nil, fmt.Errorf("invalid endpoint")
		}
		ids[e.ID] = true
		seen := map[string]bool{}
		match := false
		for _, f := range e.Implemented {
			if f == "" || seen[f] {
				return nil, fmt.Errorf("invalid feature")
			}
			seen[f] = true
			if f == feature {
				match = true
			}
		}
		for _, f := range e.Planned {
			if f == "" || seen[f] {
				return nil, fmt.Errorf("duplicate or contradictory feature")
			}
			seen[f] = true
		}
		if match {
			out = append(out, e.ID)
		}
	}
	sort.Strings(out)
	return out, nil
}
func demo() (any, error) {
	return compatible([]Endpoint{{"console-a", []string{"vector"}, nil}, {"console-b", nil, []string{"vector"}}}, "vector")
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
