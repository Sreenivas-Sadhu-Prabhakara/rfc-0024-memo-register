package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Host struct {
	Name    string
	Address int
}

func normalize(in []Host) ([]Host, error) {
	if len(in) > 256 {
		return nil, fmt.Errorf("limit")
	}
	names := map[string]bool{}
	addresses := map[int]bool{}
	out := []Host{}
	for _, h := range in {
		if len(h.Name) < 1 || len(h.Name) > 6 || h.Address < 0 || h.Address > 255 {
			return nil, fmt.Errorf("invalid mapping")
		}
		for _, c := range h.Name {
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
				return nil, fmt.Errorf("invalid name")
			}
		}
		h.Name = strings.ToUpper(h.Name)
		if names[h.Name] || addresses[h.Address] {
			return nil, fmt.Errorf("collision")
		}
		names[h.Name] = true
		addresses[h.Address] = true
		out = append(out, h)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
func demo() (any, error) { return normalize([]Host{{"bank1", 1}, {"cloud1", 2}}) }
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
