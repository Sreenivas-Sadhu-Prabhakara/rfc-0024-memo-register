package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func audit(m map[int]string) ([]int, error) {
	for k := range m {
		if k < 0 || k > 127 {
			return nil, fmt.Errorf("not ASCII")
		}
	}
	missing := []int{}
	seen := map[string]bool{}
	for i := 0; i < 128; i++ {
		s := m[i]
		if s == "" {
			missing = append(missing, i)
			continue
		}
		if seen[s] {
			return nil, fmt.Errorf("ambiguous mapping")
		}
		seen[s] = true
	}
	return missing, nil
}
func demo() (any, error) { return audit(map[int]string{65: "A", 66: "B"}) }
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
