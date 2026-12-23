package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Paper struct {
	ID     string
	Topics []string
}

func coverage(required []string, papers []Paper) ([]string, error) {
	req := map[string]bool{}
	for _, v := range required {
		if v == "" || req[v] {
			return nil, fmt.Errorf("invalid required topic")
		}
		req[v] = true
	}
	ids := map[string]bool{}
	covered := map[string]bool{}
	for _, p := range papers {
		if p.ID == "" || ids[p.ID] || len(p.Topics) == 0 {
			return nil, fmt.Errorf("invalid paper")
		}
		ids[p.ID] = true
		seen := map[string]bool{}
		for _, t := range p.Topics {
			if t == "" || seen[t] {
				return nil, fmt.Errorf("invalid paper topic")
			}
			seen[t] = true
			covered[t] = true
		}
	}
	out := []string{}
	for _, t := range required {
		if !covered[t] {
			out = append(out, t)
		}
	}
	return out, nil
}
func demo() (any, error) {
	return coverage([]string{"integration", "experiments"}, []Paper{{"fictional-paper", []string{"integration"}}})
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
