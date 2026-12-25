package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Registry map[string]bool

func (r Registry) Reserve(a, b string) error {
	if r == nil || a == "" || b == "" || a == b || r[a] || r[b] {
		return fmt.Errorf("pair unavailable")
	}
	r[a] = true
	r[b] = true
	return nil
}
func demo() (any, error) {
	r := Registry{}
	e := r.Reserve("send-channel", "receive-channel")
	return r, e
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
