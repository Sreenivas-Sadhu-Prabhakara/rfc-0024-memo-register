package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type Record struct{ Source, Key, Value string }

func merge(rs []Record) ([]Record, error) {
	values := map[string]string{}
	seen := map[[2]string]bool{}
	for _, v := range rs {
		if v.Source == "" || v.Key == "" {
			return nil, fmt.Errorf("missing identity")
		}
		id := [2]string{v.Source, v.Key}
		if seen[id] {
			return nil, fmt.Errorf("duplicate observation")
		}
		seen[id] = true
		if old, ok := values[v.Key]; ok && old != v.Value {
			return nil, fmt.Errorf("conflict")
		}
		values[v.Key] = v.Value
	}
	keys := []string{}
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := []Record{}
	for _, k := range keys {
		out = append(out, Record{"merged", k, values[k]})
	}
	return out, nil
}
func demo() (any, error) {
	return merge([]Record{{"branch-a", "product", "savings"}, {"branch-b", "product", "savings"}})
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
