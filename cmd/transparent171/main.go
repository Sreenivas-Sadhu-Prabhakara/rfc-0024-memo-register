package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func encode(p []byte) ([]byte, error) {
	if len(p) > 4096 {
		return nil, fmt.Errorf("too large")
	}
	out := []byte{0xb1}
	for _, b := range p {
		out = append(out, b)
		if b == 0x90 {
			out = append(out, b)
		}
	}
	return append(out, 0x90, 3), nil
}
func decode(f []byte) ([]byte, error) {
	if len(f) < 3 || f[0] != 0xb1 {
		return nil, fmt.Errorf("invalid type")
	}
	out := []byte{}
	for i := 1; i < len(f); i++ {
		b := f[i]
		if b == 0x90 {
			i++
			if i == len(f) {
				return nil, fmt.Errorf("dangling DLE")
			}
			switch f[i] {
			case 3:
				if i != len(f)-1 {
					return nil, fmt.Errorf("trailing data")
				}
				return out, nil
			case 0x90:
				out = append(out, 0x90)
			default:
				return nil, fmt.Errorf("illegal escape")
			}
		} else {
			out = append(out, b)
		}
		if len(out) > 4096 {
			return nil, fmt.Errorf("too large")
		}
	}
	return nil, fmt.Errorf("no terminator")
}
func demo() (any, error) {
	f, e := encode([]byte{65, 0x90, 3})
	if e != nil {
		return nil, e
	}
	p, e := decode(f)
	return map[string]any{"frame": fmt.Sprintf("%x", f), "payload": fmt.Sprintf("%x", p)}, e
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
