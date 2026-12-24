package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type Report struct{ Site, ID, Title string }

func merge(rs []Report) ([]Report, error) {
	m := map[[2]string]Report{}
	for _, v := range rs {
		if v.Site == "" || v.ID == "" || v.Title == "" {
			return nil, fmt.Errorf("missing field")
		}
		k := [2]string{v.Site, v.ID}
		if old, ok := m[k]; ok && old.Title != v.Title {
			return nil, fmt.Errorf("conflicting title")
		}
		m[k] = v
	}
	out := []Report{}
	for _, v := range m {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Site != out[j].Site {
			return out[i].Site < out[j].Site
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}
func demo() (any, error) {
	return merge([]Report{{"fictional-site", "R1", "Integration study"}, {"fictional-site", "R1", "Integration study"}})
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
