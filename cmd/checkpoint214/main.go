package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

type Check struct{ Name, State, Note string }
type Summary struct {
	Counts                 map[string]int
	ContinuousAvailability string
}

func summarize(date, scope string, cs []Check) (Summary, error) {
	r := Summary{map[string]int{}, "unproven"}
	if _, e := time.Parse("2006-01-02", date); e != nil || strings.TrimSpace(scope) == "" || len(cs) > 1000 {
		return r, fmt.Errorf("invalid snapshot")
	}
	seen := map[string]bool{}
	for _, c := range cs {
		if strings.TrimSpace(c.Name) == "" || seen[c.Name] {
			return r, fmt.Errorf("invalid name")
		}
		seen[c.Name] = true
		switch c.State {
		case "verified", "unverified", "not-applicable":
		case "comment":
			if strings.TrimSpace(c.Note) == "" {
				return r, fmt.Errorf("missing note")
			}
		default:
			return r, fmt.Errorf("invalid state")
		}
		r.Counts[c.State]++
	}
	return r, nil
}
func demo() (any, error) {
	return summarize("1971-08-21", "fictional reset-only exercise", []Check{{"reset", "verified", ""}, {"echo", "unverified", ""}})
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
