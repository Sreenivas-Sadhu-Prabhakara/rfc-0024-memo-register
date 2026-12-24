package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Result struct {
	Attempts int
	FailedAt int
}

func execute(repeats int, outcomes []bool) (Result, error) {
	if repeats <= 0 {
		repeats = 1
	}
	if repeats > 1000 || len(outcomes) < repeats {
		return Result{}, fmt.Errorf("invalid simulation")
	}
	v := Result{FailedAt: -1}
	for i := 0; i < repeats; i++ {
		v.Attempts++
		if !outcomes[i] {
			v.FailedAt = i
			break
		}
	}
	return v, nil
}
func demo() (any, error) { return execute(4, []bool{true, false, true, true}) }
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
