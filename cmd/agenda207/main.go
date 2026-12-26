package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Slot struct {
	ID         string
	Start, End int
	Attendees  []string
}
type Conflict struct {
	A, B      string
	Attendees []string
}

func conflicts(slots []Slot) ([]Conflict, error) {
	if len(slots) > 200 {
		return nil, fmt.Errorf("too many sessions")
	}
	ids := map[string]bool{}
	sets := []map[string]bool{}
	for _, s := range slots {
		if strings.TrimSpace(s.ID) == "" || ids[s.ID] || s.Start < 0 || s.End <= s.Start || len(s.Attendees) > 100 {
			return nil, fmt.Errorf("invalid session")
		}
		ids[s.ID] = true
		m := map[string]bool{}
		for _, a := range s.Attendees {
			if strings.TrimSpace(a) == "" || m[a] {
				return nil, fmt.Errorf("invalid attendee")
			}
			m[a] = true
		}
		sets = append(sets, m)
	}
	out := []Conflict{}
	for i, a := range slots {
		for j := i + 1; j < len(slots); j++ {
			b := slots[j]
			if a.Start < b.End && b.Start < a.End {
				common := []string{}
				for x := range sets[i] {
					if sets[j][x] {
						common = append(common, x)
					}
				}
				sort.Strings(common)
				if len(common) > 0 {
					out = append(out, Conflict{a.ID, b.ID, common})
				}
			}
		}
	}
	return out, nil
}
func demo() (any, error) {
	return conflicts([]Slot{{"implementation", 0, 60, []string{"network", "payments"}}, {"cloud-review", 45, 90, []string{"cloud", "network"}}, {"plenary", 90, 120, []string{"network", "payments", "cloud"}}})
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
