package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
)

type Event struct {
	ID    string
	Host  string
	Units int64
}
type Difference struct {
	Host           string
	Recorded       int64
	Declared       int64
	HasDeclaration bool
}

func reconcile(events []Event, declared map[string]int64) ([]Difference, error) {
	sums := map[string]int64{}
	ids := map[string]bool{}
	for _, e := range events {
		if e.ID == "" || e.Host == "" || e.Units < 0 || ids[e.ID] {
			return nil, fmt.Errorf("invalid event")
		}
		ids[e.ID] = true
		if e.Units > math.MaxInt64-sums[e.Host] {
			return nil, fmt.Errorf("usage overflow")
		}
		sums[e.Host] += e.Units
	}
	for h, v := range declared {
		if h == "" || v < 0 {
			return nil, fmt.Errorf("invalid declaration")
		}
		if _, ok := sums[h]; !ok {
			sums[h] = 0
		}
	}
	keys := []string{}
	for h := range sums {
		keys = append(keys, h)
	}
	sort.Strings(keys)
	out := []Difference{}
	for _, h := range keys {
		v, ok := declared[h]
		if !ok || v != sums[h] {
			out = append(out, Difference{h, sums[h], v, ok})
		}
	}
	return out, nil
}

func demo() (any, error) {
	return reconcile([]Event{{"cpu-1", "cloud-a", 12}, {"cpu-2", "cloud-a", 8}, {"cpu-3", "cloud-b", 5}}, map[string]int64{"cloud-a": 20, "cloud-b": 4})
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
