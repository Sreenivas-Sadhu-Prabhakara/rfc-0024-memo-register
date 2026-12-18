package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func lines(data []byte) (int, error) {
	if len(data) > 4096 {
		return 0, fmt.Errorf("input too large")
	}
	n := 0
	for i := 0; i < len(data); i++ {
		b := data[i]
		if b > 127 {
			return 0, fmt.Errorf("not ASCII data")
		}
		if b == '\r' {
			if i+1 == len(data) || data[i+1] != '\n' {
				return 0, fmt.Errorf("bare CR")
			}
			n++
			i++
		} else if b == '\n' {
			return 0, fmt.Errorf("bare LF")
		}
	}
	return n, nil
}

func demo() (any, error) {
	n, e := lines([]byte("balance ready\r\nnext command"))
	return map[string]any{"complete_lines": n, "error": e}, nil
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
