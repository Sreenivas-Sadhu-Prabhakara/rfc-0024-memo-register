package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func project(row map[string]string, fields []string, allowed map[string]bool) (map[string]string, error) {
	out := map[string]string{}
	for _, f := range fields {
		v, ok := row[f]
		if f == "" || !ok || !allowed[f] {
			return nil, fmt.Errorf("field unavailable")
		}
		if _, ok := out[f]; ok {
			return nil, fmt.Errorf("duplicate field")
		}
		out[f] = v
	}
	return out, nil
}
func demo() (any, error) {
	return project(map[string]string{"account": "fictional", "internal": "hidden"}, []string{"account"}, map[string]bool{"account": true})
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
