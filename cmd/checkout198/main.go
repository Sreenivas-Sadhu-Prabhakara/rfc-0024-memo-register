package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Evidence struct {
	Environment, Load string
	Results           map[string]string
}
type Finding struct{ Check, Result string }

func checkout(required []string, e Evidence) ([]Finding, error) {
	if strings.TrimSpace(e.Environment) == "" || strings.TrimSpace(e.Load) == "" {
		return nil, fmt.Errorf("missing context")
	}
	seen := map[string]bool{}
	for _, k := range required {
		if k == "" || seen[k] {
			return nil, fmt.Errorf("invalid check")
		}
		seen[k] = true
	}
	for k, v := range e.Results {
		if !seen[k] || (v != "pass" && v != "fail" && v != "untested") {
			return nil, fmt.Errorf("invalid result")
		}
	}
	out := []Finding{}
	for _, k := range required {
		v := e.Results[k]
		if v == "" {
			v = "untested"
		}
		if v != "pass" {
			out = append(out, Finding{k, v})
		}
	}
	return out, nil
}
func demo() (any, error) {
	return checkout([]string{"contract", "load responses"}, Evidence{"fictional lab", "moderate", map[string]string{"contract": "pass", "load responses": "untested"}})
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
