package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Recipient struct{ ID, List string }

func plan(sender string, rs []Recipient) ([]string, error) {
	if sender != "site" && sender != "nic" {
		return nil, fmt.Errorf("unknown sender")
	}
	if len(rs) > 1000 {
		return nil, fmt.Errorf("too many recipients")
	}
	out := []string{}
	seen := map[string]bool{}
	for _, r := range rs {
		if strings.TrimSpace(r.ID) == "" || (r.List != "A" && r.List != "B" && r.List != "C") {
			return nil, fmt.Errorf("invalid recipient")
		}
		if (sender == "nic" || r.List == "A") && !seen[r.ID] {
			seen[r.ID] = true
			out = append(out, r.ID)
		}
	}
	sort.Strings(out)
	return out, nil
}
func main() {
	v, e := plan("site", []Recipient{{"cloud-liaison", "A"}, {"station", "C"}, {"bank-liaison", "A"}})
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	if e = json.NewEncoder(os.Stdout).Encode(v); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
