package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func resolve(names []string, q string) (string, error) {
	if len(names) > 100 {
		return "", fmt.Errorf("limit")
	}
	valid := func(s string) bool {
		if len(s) == 0 || len(s) > 32 {
			return false
		}
		for _, c := range s {
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
				return false
			}
		}
		return true
	}
	if !valid(q) {
		return "", fmt.Errorf("invalid query")
	}
	seen := map[string]bool{}
	matches := []string{}
	for _, n := range names {
		if !valid(n) {
			return "", fmt.Errorf("invalid name")
		}
		n = strings.ToUpper(n)
		if seen[n] {
			return "", fmt.Errorf("duplicate")
		}
		seen[n] = true
		if strings.HasPrefix(n, strings.ToUpper(q)) {
			matches = append(matches, n)
		}
	}
	if len(matches) != 1 {
		return "", fmt.Errorf("unknown or ambiguous")
	}
	return matches[0], nil
}
func demo() (any, error) { return resolve([]string{"SIN", "SORT", "STATE"}, "si") }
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
