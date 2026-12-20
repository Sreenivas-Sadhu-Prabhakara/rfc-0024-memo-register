package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Job struct {
	Supplied bool
	Started  bool
	Params   []string
}

func (j *Job) Supply(p []string) error {
	if j.Started {
		return fmt.Errorf("already started")
	}
	j.Params = append([]string{}, p...)
	j.Supplied = true
	return nil
}
func (j *Job) Start() error {
	if !j.Supplied || j.Started {
		return fmt.Errorf("not startable")
	}
	j.Started = true
	return nil
}
func demo() (any, error) {
	j := Job{}
	_ = j.Supply([]string{"fictional-report"})
	_ = j.Start()
	return j, nil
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
