package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Binding struct {
	Name        string
	IMP, Host   int
	From, Until int64
}
type Active struct {
	Name    string
	Address int
}

func address(imp, host int) (int, error) {
	if imp < 1 || imp > 63 || host < 0 || host > 3 {
		return 0, fmt.Errorf("invalid address parts")
	}
	return host*64 + imp, nil
}
func activeAt(bs []Binding, at int64) ([]Active, error) {
	if len(bs) > 500 || at < 0 {
		return nil, fmt.Errorf("invalid limits")
	}
	as := []int{}
	for _, b := range bs {
		a, e := address(b.IMP, b.Host)
		if e != nil || strings.TrimSpace(b.Name) == "" || b.From < 0 || b.Until <= b.From {
			return nil, fmt.Errorf("invalid binding")
		}
		as = append(as, a)
	}
	for i, a := range bs {
		for j := i + 1; j < len(bs); j++ {
			b := bs[j]
			if (a.Name == b.Name || as[i] == as[j]) && a.From < b.Until && b.From < a.Until {
				return nil, fmt.Errorf("overlapping assignment")
			}
		}
	}
	out := []Active{}
	for i, b := range bs {
		if b.From <= at && at < b.Until {
			out = append(out, Active{b.Name, as[i]})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
func demo() (any, error) {
	return activeAt([]Binding{{"ledger-demo", 5, 0, 0, 100}, {"ledger-demo", 5, 1, 100, 200}, {"audit-demo", 5, 0, 100, 200}}, 100)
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
