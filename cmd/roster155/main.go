package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type Person struct{ ID, Role string }
type Diff struct{ Added, Removed, Changed []string }

func diff(old, next []Person) (Diff, error) {
	build := func(ps []Person) (map[string]string, error) {
		m := map[string]string{}
		for _, p := range ps {
			if p.ID == "" || p.Role == "" {
				return nil, fmt.Errorf("empty identity")
			}
			if _, ok := m[p.ID]; ok {
				return nil, fmt.Errorf("duplicate ID")
			}
			m[p.ID] = p.Role
		}
		return m, nil
	}
	a, e := build(old)
	if e != nil {
		return Diff{}, e
	}
	b, e := build(next)
	if e != nil {
		return Diff{}, e
	}
	d := Diff{[]string{}, []string{}, []string{}}
	for k, v := range a {
		if w, ok := b[k]; !ok {
			d.Removed = append(d.Removed, k)
		} else if v != w {
			d.Changed = append(d.Changed, k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			d.Added = append(d.Added, k)
		}
	}
	sort.Strings(d.Added)
	sort.Strings(d.Removed)
	sort.Strings(d.Changed)
	return d, nil
}
func demo() (any, error) {
	return diff([]Person{{"site-a", "liaison"}}, []Person{{"site-a", "agent"}, {"site-b", "liaison"}})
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
