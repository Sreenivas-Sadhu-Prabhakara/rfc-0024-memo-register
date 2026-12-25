package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Finding struct{ Check, Status string }

func audit(required []string, evidence map[string]string) ([]Finding, error) {
	seen := map[string]bool{}
	for _, x := range required {
		if x == "" || seen[x] {
			return nil, fmt.Errorf("invalid check")
		}
		seen[x] = true
	}
	for k, v := range evidence {
		if !seen[k] || (v != "verified" && v != "partial" && v != "unverified") {
			return nil, fmt.Errorf("invalid evidence")
		}
	}
	out := []Finding{}
	for _, x := range required {
		v := evidence[x]
		if v == "" {
			v = "unverified"
		}
		if v != "verified" {
			out = append(out, Finding{x, v})
		}
	}
	return out, nil
}
func demo() (any, error) {
	return audit([]string{"API contract", "load behavior"}, map[string]string{"API contract": "verified", "load behavior": "partial"})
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
