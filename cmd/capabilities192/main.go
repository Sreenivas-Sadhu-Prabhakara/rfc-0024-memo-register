package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type Terminal struct {
	ID           string
	Capabilities []string
}

func eligible(required []string, ts []Terminal) ([]string, error) {
	req := map[string]bool{}
	for _, x := range required {
		if x == "" || req[x] {
			return nil, fmt.Errorf("invalid requirement")
		}
		req[x] = true
	}
	ids := map[string]bool{}
	out := []string{}
	for _, t := range ts {
		if t.ID == "" || ids[t.ID] {
			return nil, fmt.Errorf("invalid terminal")
		}
		ids[t.ID] = true
		caps := map[string]bool{}
		for _, x := range t.Capabilities {
			if x == "" || caps[x] {
				return nil, fmt.Errorf("invalid capability")
			}
			caps[x] = true
		}
		ok := true
		for x := range req {
			if !caps[x] {
				ok = false
			}
		}
		if ok {
			out = append(out, t.ID)
		}
	}
	sort.Strings(out)
	return out, nil
}
func demo() (any, error) {
	return eligible([]string{"text"}, []Terminal{{"fictional-console", []string{"text", "pointing"}}})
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
