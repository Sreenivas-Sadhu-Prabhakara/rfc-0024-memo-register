package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Deployment struct{ Hardware, Software, Installed bool }

func inspect(d Deployment) []string {
	out := []string{}
	if !d.Hardware {
		out = append(out, "hardware disconnected")
	}
	if !d.Software {
		out = append(out, "software unchecked")
	}
	if !d.Installed {
		out = append(out, "installation incomplete")
	}
	return out
}
func demo() (any, error) { return inspect(Deployment{Hardware: true}), nil }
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
