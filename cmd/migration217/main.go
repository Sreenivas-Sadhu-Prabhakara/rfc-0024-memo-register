package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Profile struct {
	Service, Revision   string
	Socket              int
	LeadingType, Duplex bool
}

func migration(p Profile) ([]string, error) {
	if (p.Service != "RJE" && p.Service != "RJOR") || (p.Revision != "old" && p.Revision != "new") {
		return nil, fmt.Errorf("unknown profile")
	}
	if p.Socket < 0 || p.Socket > 65535 {
		return nil, fmt.Errorf("invalid socket")
	}
	base := 0x200
	if p.Service == "RJOR" {
		base = 0x300
	}
	wantType := true
	wantDuplex := p.Service == "RJOR"
	if p.Revision == "new" {
		base++
		wantType = false
		wantDuplex = true
	}
	out := []string{}
	if p.Socket != base {
		out = append(out, "socket mismatch")
	}
	if p.LeadingType != wantType {
		out = append(out, "leading type mismatch")
	}
	if p.Duplex != wantDuplex {
		out = append(out, "duplex mismatch")
	}
	return out, nil
}
func demo() (any, error) { return migration(Profile{"RJE", "new", 0x200, true, false}) }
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
