package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Pair struct{ From, To string }

func missing(hosts []string, passed []Pair) ([]Pair, error) {
	if len(hosts) > 100 || len(passed) > 10000 {
		return nil, fmt.Errorf("limit")
	}
	hs := map[string]bool{}
	for _, h := range hosts {
		if strings.TrimSpace(h) == "" || hs[h] {
			return nil, fmt.Errorf("invalid host")
		}
		hs[h] = true
	}
	seen := map[Pair]bool{}
	for _, p := range passed {
		if !hs[p.From] || !hs[p.To] || p.From == p.To {
			return nil, fmt.Errorf("invalid pair")
		}
		seen[p] = true
	}
	out := []Pair{}
	for _, a := range hosts {
		for _, b := range hosts {
			p := Pair{a, b}
			if a != b && !seen[p] {
				out = append(out, p)
			}
		}
	}
	return out, nil
}
func demo() (any, error) {
	return missing([]string{"bank-demo", "cloud-demo"}, []Pair{{"bank-demo", "cloud-demo"}})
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
