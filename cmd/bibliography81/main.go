package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Reference struct{ Title, URL string }

func audit(in []Reference) ([]string, error) {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range in {
		if v.Title == "" {
			return nil, fmt.Errorf("missing title")
		}
		if seen[v.Title] {
			out = append(out, "duplicate: "+v.Title)
		}
		seen[v.Title] = true
		if v.URL == "" {
			out = append(out, "missing URL: "+v.Title)
		}
	}
	return out, nil
}
func main() { v, _ := audit([]Reference{{"Network study", ""}}); emit(v) }
