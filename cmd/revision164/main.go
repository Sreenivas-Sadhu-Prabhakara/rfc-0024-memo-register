package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type Revision struct {
	Task     string
	Sequence int
	Value    string
}

func latest(rs []Revision) ([]Revision, error) {
	m := map[string]Revision{}
	for _, v := range rs {
		old, ok := m[v.Task]
		if v.Task == "" || v.Value == "" || v.Sequence < 1 || ok && v.Sequence <= old.Sequence {
			return nil, fmt.Errorf("invalid revision order")
		}
		m[v.Task] = v
	}
	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := []Revision{}
	for _, k := range keys {
		out = append(out, m[k])
	}
	return out, nil
}
func demo() (any, error) { return latest([]Revision{{"launch", 1, "June"}, {"launch", 2, "July"}}) }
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
