package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func missing(required, available []string) ([]string, error) {
	seen := map[string]bool{}
	for _, v := range available {
		if v == "" {
			return nil, fmt.Errorf("empty capability")
		}
		seen[v] = true
	}
	out := []string{}
	used := map[string]bool{}
	for _, v := range required {
		if v == "" || used[v] {
			return nil, fmt.Errorf("invalid requirements")
		}
		used[v] = true
		if !seen[v] {
			out = append(out, v)
		}
	}
	return out, nil
}
func main() { v, _ := missing([]string{"vector", "color"}, []string{"vector"}); emit(v) }
