package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Failure struct {
	Error      bool
	Boundaries bool
	Duplex     bool
	OneSide    bool
	CanFlush   bool
}

func recovery(f Failure) string {
	if !f.Error {
		return "none"
	}
	if f.Boundaries && f.Duplex && f.OneSide {
		return "transaction-abort"
	}
	if f.CanFlush {
		return "resynchronize"
	}
	return "reconnect"
}

func demo() (any, error) {
	return []string{recovery(Failure{true, true, true, true, false}), recovery(Failure{true, false, true, true, true}), recovery(Failure{Error: true})}, nil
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
