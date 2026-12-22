package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type Recipient struct{ ID, Group string }

func plan(origin string, rs []Recipient) ([]string, error) {
	if origin != "site" && origin != "NIC" {
		return nil, fmt.Errorf("unknown origin")
	}
	seen := map[string]bool{}
	for _, r := range rs {
		if r.ID == "" || (r.Group != "A" && r.Group != "B" && r.Group != "C") {
			return nil, fmt.Errorf("invalid recipient")
		}
		if origin == "NIC" || r.Group == "A" {
			seen[r.ID] = true
		}
	}
	out := []string{}
	for id := range seen {
		out = append(out, id)
	}
	sort.Strings(out)
	return out, nil
}
func demo() (any, error) {
	return plan("NIC", []Recipient{{"fictional-site", "A"}, {"fictional-agent", "C"}})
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
