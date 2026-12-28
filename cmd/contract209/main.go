package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Contract struct{ MaximumStartupMS *int64 }
type Finding struct{ Outcome, Reason string }

func assess(c Contract, timeout int64) (Finding, error) {
	if timeout <= 0 {
		return Finding{}, fmt.Errorf("timeout must be positive")
	}
	if c.MaximumStartupMS == nil {
		return Finding{"unproven", "No documented startup bound; observed timings cannot establish a guarantee"}, nil
	}
	if *c.MaximumStartupMS < 0 {
		return Finding{}, fmt.Errorf("negative guarantee")
	}
	if timeout <= *c.MaximumStartupMS {
		return Finding{"risk", "Timeout must exceed the documented bound under this lab policy"}, nil
	}
	return Finding{"within-contract", "Timeout exceeds documented startup bound; this does not establish service health"}, nil
}
func main() {
	v, e := assess(Contract{}, 5000)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	if e = json.NewEncoder(os.Stdout).Encode(v); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
