package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Spool struct {
	Current  string
	Accepted []string
}

func (s *Spool) Begin(id string) error {
	if id == "" || s.Current != "" {
		return fmt.Errorf("invalid begin")
	}
	for _, a := range s.Accepted {
		if a == id {
			return fmt.Errorf("duplicate job")
		}
	}
	s.Current = id
	return nil
}
func (s *Spool) Acknowledge() error {
	if s.Current == "" {
		return fmt.Errorf("no partial job")
	}
	s.Accepted = append(s.Accepted, s.Current)
	s.Current = ""
	return nil
}
func (s *Spool) Fail() { s.Current = "" }
func demo() (any, error) {
	s := Spool{}
	_ = s.Begin("accepted-job")
	_ = s.Acknowledge()
	_ = s.Begin("partial-job")
	s.Fail()
	return s, nil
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
