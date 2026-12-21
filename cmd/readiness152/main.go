package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Evidence struct{ OS, Hardware, NCP, Tested bool }

func blockers(e Evidence) []string {
	out := []string{}
	for _, v := range []struct {
		name string
		ok   bool
	}{{"OS migration", e.OS}, {"hardware interface", e.Hardware}, {"NCP integration", e.NCP}, {"testing", e.Tested}} {
		if !v.ok {
			out = append(out, v.name)
		}
	}
	return out
}
func demo() (any, error) {
	return blockers(Evidence{OS: true, Hardware: false, NCP: false, Tested: false}), nil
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
