package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Plan struct {
	ReplacementReady   bool
	MaintenanceCovered bool
	Consumers          []string
}

func audit(p Plan) ([]string, error) {
	seen := map[string]bool{}
	for _, c := range p.Consumers {
		if c == "" || seen[c] {
			return nil, fmt.Errorf("invalid consumer")
		}
		seen[c] = true
	}
	out := []string{}
	if !p.ReplacementReady {
		out = append(out, "replacement not ready")
	}
	if !p.MaintenanceCovered {
		out = append(out, "maintenance uncovered")
	}
	if len(p.Consumers) > 0 {
		out = append(out, "consumers remain")
	}
	return out, nil
}

func demo() (any, error) { return audit(Plan{true, true, []string{"legacy-clearing-job"}}) }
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
