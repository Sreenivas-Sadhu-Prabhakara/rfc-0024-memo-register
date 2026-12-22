package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Sockets struct{ Bootstrap, Receive, Send uint32 }

func allocate(u uint32) (Sockets, error) {
	if u&1 != 0 || u > ^uint32(0)-3 {
		return Sockets{}, fmt.Errorf("invalid base")
	}
	return Sockets{u, u + 2, u + 3}, nil
}
func demo() (any, error) { return allocate(100) }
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
