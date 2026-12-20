package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func check(trace []string, requires map[string][]string) error {
	seen := map[string]bool{}
	for _, event := range trace {
		deps, ok := requires[event]
		if !ok || seen[event] {
			return fmt.Errorf("unknown or duplicate event")
		}
		for _, d := range deps {
			if !seen[d] {
				return fmt.Errorf("missing predecessor %s", d)
			}
		}
		seen[event] = true
	}
	if len(seen) != len(requires) {
		return fmt.Errorf("incomplete trace")
	}
	return nil
}
func demo() (any, error) {
	e := check([]string{"close", "match", "reuse"}, map[string][]string{"close": nil, "match": {"close"}, "reuse": {"match"}})
	return map[string]bool{"valid_order": e == nil}, e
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
