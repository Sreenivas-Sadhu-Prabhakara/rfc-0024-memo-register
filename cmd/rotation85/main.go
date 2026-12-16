package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func next(sites []string, last string) (string, error) {
	seen := map[string]bool{}
	for _, s := range sites {
		if s == "" || seen[s] {
			return "", fmt.Errorf("invalid sites")
		}
		seen[s] = true
	}
	if len(sites) == 0 {
		return "", fmt.Errorf("empty sites")
	}
	for i, s := range sites {
		if s == last {
			return sites[(i+1)%len(sites)], nil
		}
	}
	return "", fmt.Errorf("unknown previous host")
}
func main() { v, _ := next([]string{"site-a", "site-b", "site-c"}, "site-a"); emit(v) }
