package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func missing(topics []string) ([]string, error) {
	seen := map[string]bool{}
	for _, v := range topics {
		if v == "" || seen[v] {
			return nil, fmt.Errorf("empty or duplicate topic")
		}
		seen[v] = true
	}
	out := []string{}
	for _, v := range []string{"accounting", "documentation", "messaging", "access"} {
		if !seen[v] {
			out = append(out, v)
		}
	}
	return out, nil
}
func main() { v, _ := missing([]string{"accounting", "documentation"}); emit(v) }
