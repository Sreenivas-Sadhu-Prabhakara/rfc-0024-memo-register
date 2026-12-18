package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type Task struct {
	Name     string
	Done     bool
	Requires []string
}

func ready(tasks []Task) ([]string, error) {
	m := map[string]Task{}
	for _, v := range tasks {
		if v.Name == "" {
			return nil, fmt.Errorf("empty task")
		}
		if _, ok := m[v.Name]; ok {
			return nil, fmt.Errorf("duplicate task")
		}
		m[v.Name] = v
	}
	state := map[string]int{}
	var visit func(string) error
	visit = func(k string) error {
		v, ok := m[k]
		if !ok {
			return fmt.Errorf("missing dependency %s", k)
		}
		if state[k] == 1 {
			return fmt.Errorf("cycle")
		}
		if state[k] == 2 {
			return nil
		}
		state[k] = 1
		seen := map[string]bool{}
		for _, d := range v.Requires {
			if seen[d] {
				return fmt.Errorf("duplicate dependency")
			}
			seen[d] = true
			if e := visit(d); e != nil {
				return e
			}
		}
		state[k] = 2
		return nil
	}
	for k := range m {
		if e := visit(k); e != nil {
			return nil, e
		}
	}
	out := []string{}
	for _, v := range tasks {
		ok := !v.Done
		for _, d := range v.Requires {
			ok = ok && m[d].Done
		}
		if ok {
			out = append(out, v.Name)
		}
	}
	sort.Strings(out)
	return out, nil
}

func demo() (any, error) {
	return ready([]Task{{"contract", true, nil}, {"implementation", false, []string{"contract"}}, {"remote-test", false, []string{"implementation"}}})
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
