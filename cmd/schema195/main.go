package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Field struct{ Name, Type string }

func read(row map[string]string, schema []Field, name string) (any, error) {
	types := map[string]string{}
	for _, f := range schema {
		if f.Name == "" || (f.Type != "text" && f.Type != "decimal") {
			return nil, fmt.Errorf("invalid schema")
		}
		if _, ok := types[f.Name]; ok {
			return nil, fmt.Errorf("duplicate field")
		}
		types[f.Name] = f.Type
	}
	typ, ok := types[name]
	if !ok {
		return nil, fmt.Errorf("unknown field")
	}
	s, ok := row[name]
	if !ok {
		return nil, fmt.Errorf("missing value")
	}
	if typ == "text" {
		return s, nil
	}
	digits := s
	if strings.HasPrefix(digits, "-") {
		digits = digits[1:]
	}
	if digits == "" {
		return nil, fmt.Errorf("empty decimal")
	}
	for _, c := range digits {
		if c < '0' || c > '9' {
			return nil, fmt.Errorf("invalid decimal")
		}
	}
	v, e := strconv.ParseInt(s, 10, 64)
	if e != nil {
		return nil, e
	}
	return v, nil
}
func demo() (any, error) {
	return read(map[string]string{"units": "125"}, []Field{{"units", "decimal"}}, "units")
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
