package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func lint(s string) error {
	if len(s) > 65536 {
		return fmt.Errorf("too large")
	}
	i := strings.IndexByte(s, '\f')
	if i < 0 || strings.TrimSpace(s[:i]) == "" {
		return fmt.Errorf("address missing")
	}
	col, lines := 0, 0
	for j := 0; j < len(s); j++ {
		b := s[j]
		switch b {
		case '\f':
			col = 0
			lines = 0
		case '\r':
			if j+1 == len(s) || s[j+1] != '\n' {
				return fmt.Errorf("bare CR")
			}
			j++
			lines++
			col = 0
			if lines > 66 {
				return fmt.Errorf("page too long")
			}
		default:
			if b < 32 || b > 126 {
				return fmt.Errorf("invalid character")
			}
			col++
			if col > 72 || lines >= 66 {
				return fmt.Errorf("line or page too long")
			}
		}
	}
	return nil
}
func demo() (any, error) {
	e := lint("Fictional sender to recipient\fReport ready\r\n")
	return map[string]bool{"valid_print_layout": e == nil}, e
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
