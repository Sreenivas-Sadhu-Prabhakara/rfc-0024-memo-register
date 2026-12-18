package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func unescape(s string) (string, error) {
	table := map[rune]rune{'(': '[', ')': ']', '6': '{', '9': '}', '/': '\\', '\'': '\'', '"': '^', '-': '~', '¢': '¢', '\b': '\b'}
	r := []rune(s)
	out := []rune{}
	for i := 0; i < len(r); i++ {
		c := r[i]
		if c == '¢' {
			i++
			if i == len(r) {
				return "", fmt.Errorf("dangling escape")
			}
			v, ok := table[r[i]]
			if !ok {
				return "", fmt.Errorf("unsupported escape")
			}
			out = append(out, v)
		} else {
			if c < 32 || c > 126 {
				return "", fmt.Errorf("unsupported literal")
			}
			out = append(out, c)
		}
	}
	return string(out), nil
}

func demo() (any, error) { return unescape("account¢(42¢)¢6ready¢9") }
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
