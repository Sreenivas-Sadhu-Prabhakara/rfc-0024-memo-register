package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func replace(roster []string, old, next string) ([]string, error) {
	if old == "" || next == "" || old == next {
		return nil, fmt.Errorf("invalid replacement")
	}
	out := append([]string{}, roster...)
	found := -1
	for i, v := range out {
		if v == next {
			return nil, fmt.Errorf("replacement already exists")
		}
		if v == old {
			if found >= 0 {
				return nil, fmt.Errorf("duplicate old entry")
			}
			found = i
		}
	}
	if found < 0 {
		return nil, fmt.Errorf("missing old entry")
	}
	out[found] = next
	return out, nil
}
func main() { v, _ := replace([]string{"team-a", "team-b"}, "team-a", "team-c"); emit(v) }
