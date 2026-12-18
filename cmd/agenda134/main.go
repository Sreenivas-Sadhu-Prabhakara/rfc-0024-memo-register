package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type Talk struct {
	Name    string
	Minutes int
}

func allocate(talks []Talk, budget int) ([]int, error) {
	if budget < 0 || budget > 10000 || len(talks) == 0 || len(talks) > 1000 {
		return nil, fmt.Errorf("invalid dimensions")
	}
	sum := 0
	seen := map[string]bool{}
	for _, v := range talks {
		if v.Name == "" || seen[v.Name] || v.Minutes <= 0 || v.Minutes > 10000 {
			return nil, fmt.Errorf("invalid talk")
		}
		seen[v.Name] = true
		sum += v.Minutes
	}
	out := make([]int, len(talks))
	rem := make([]int, len(talks))
	order := make([]int, len(talks))
	used := 0
	for i, v := range talks {
		product := v.Minutes * budget
		out[i] = product / sum
		rem[i] = product % sum
		order[i] = i
		used += out[i]
	}
	sort.SliceStable(order, func(i, j int) bool { return rem[order[i]] > rem[order[j]] })
	for k := 0; k < budget-used; k++ {
		out[order[k]]++
	}
	return out, nil
}

func demo() (any, error) {
	return allocate([]Talk{{"API contracts", 30}, {"recovery", 20}, {"migration", 10}}, 45)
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
