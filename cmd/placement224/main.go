package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Site struct {
	ID                          string
	Storage, Server, Formatting bool
}

func eligible(sites []Site) ([]string, error) {
	if len(sites) > 1000 {
		return nil, fmt.Errorf("limit")
	}
	out := []string{}
	seen := map[string]bool{}
	for _, s := range sites {
		if strings.TrimSpace(s.ID) == "" || seen[s.ID] {
			return nil, fmt.Errorf("invalid site")
		}
		seen[s.ID] = true
		if s.Storage && s.Server && s.Formatting {
			out = append(out, s.ID)
		}
	}
	sort.Strings(out)
	return out, nil
}
func demo() (any, error) {
	return eligible([]Site{{"branch-demo", false, false, false}, {"central-demo", true, true, true}})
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
