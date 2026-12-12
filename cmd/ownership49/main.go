package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Request struct {
	Actor     string `json:"actor"`
	Owner     string `json:"owner"`
	Operation string `json:"operation"`
}
type Result struct {
	Request
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

func check(r Request) (Result, error) {
	v := Result{Request: r}
	if r.Actor == "" || r.Owner == "" {
		return v, fmt.Errorf("actor and owner required")
	}
	switch r.Operation {
	case "connect", "accept", "send", "receive":
	default:
		return v, fmt.Errorf("unsupported operation")
	}
	v.Allowed = r.Actor == r.Owner
	v.Reason = "owner mismatch"
	if v.Allowed {
		v.Reason = "matching owner"
	}
	return v, nil
}
func main() {
	var r Request
	if e := json.NewDecoder(os.Stdin).Decode(&r); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	v, e := check(r)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	json.NewEncoder(os.Stdout).Encode(v)
}
