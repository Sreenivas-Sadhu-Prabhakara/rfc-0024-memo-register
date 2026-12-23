package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Participant struct{ ID, Topic string }

func validate(ps []Participant) error {
	if len(ps) > 65 {
		return fmt.Errorf("capacity exceeded")
	}
	seen := map[string]bool{}
	for _, p := range ps {
		if p.ID == "" || p.Topic == "" || seen[p.ID] {
			return fmt.Errorf("invalid participant")
		}
		seen[p.ID] = true
	}
	return nil
}
func demo() (any, error) {
	ps := []Participant{{"fictional-reviewer", "API integration"}}
	return ps, validate(ps)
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
