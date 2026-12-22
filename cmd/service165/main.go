package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Service struct {
	Socket                uint32
	SendSize, ReceiveSize int
}

func validate(ss []Service) error {
	seen := map[uint32]bool{}
	for _, s := range ss {
		if s.Socket&1 == 0 || s.SendSize < 1 || s.SendSize > 255 || s.ReceiveSize < 1 || s.ReceiveSize > 255 || seen[s.Socket] {
			return fmt.Errorf("invalid service")
		}
		seen[s.Socket] = true
	}
	return nil
}
func demo() (any, error) { ss := []Service{{1, 8, 8}}; return ss, validate(ss) }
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
