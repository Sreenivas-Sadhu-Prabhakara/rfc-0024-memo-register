package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Rule struct{ From, To string }

func rewrite(input string, rules []Rule) (string, error) {
	if len(input) > 4096 || len(rules) > 64 {
		return "", fmt.Errorf("limit")
	}
	for _, r := range rules {
		if r.From == "" {
			return "", fmt.Errorf("empty pattern")
		}
	}
	out := ""
	for len(input) > 0 {
		found := false
		for _, r := range rules {
			if strings.HasPrefix(input, r.From) {
				out += r.To
				input = input[len(r.From):]
				found = true
				break
			}
		}
		if !found {
			return "", fmt.Errorf("unmatched input")
		}
		if len(out) > 4096 {
			return "", fmt.Errorf("output limit")
		}
	}
	return out, nil
}
func main() { v, _ := rewrite("abba", []Rule{{"ab", "X"}, {"a", "A"}, {"b", "B"}}); emit(v) }
