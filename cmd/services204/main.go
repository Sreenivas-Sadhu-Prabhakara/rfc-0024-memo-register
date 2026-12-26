package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Service struct {
	Namespace, Name, State string
	ID                     int
}

func registry(records []Service) ([]Service, error) {
	if len(records) > 1000 {
		return nil, fmt.Errorf("too many records")
	}
	names := map[string]map[string]bool{}
	ids := map[string]map[int]bool{}
	for _, r := range records {
		if strings.TrimSpace(r.Namespace) == "" || strings.TrimSpace(r.Name) == "" || r.ID < 1 || r.ID > 65535 || (r.State != "assigned" && r.State != "reserved") {
			return nil, fmt.Errorf("invalid record")
		}
		if names[r.Namespace] == nil {
			names[r.Namespace] = map[string]bool{}
			ids[r.Namespace] = map[int]bool{}
		}
		if names[r.Namespace][r.Name] || ids[r.Namespace][r.ID] {
			return nil, fmt.Errorf("collision")
		}
		names[r.Namespace][r.Name] = true
		ids[r.Namespace][r.ID] = true
	}
	out := append([]Service{}, records...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Namespace != out[j].Namespace {
			return out[i].Namespace < out[j].Namespace
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}
func demo() (any, error) {
	return registry([]Service{{"payments-lab", "ledger", "assigned", 8001}, {"payments-lab", "future-audit", "reserved", 8002}, {"cloud-lab", "metrics", "assigned", 8001}})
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
