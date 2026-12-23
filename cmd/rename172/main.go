package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Store struct {
	Files   map[string]string
	Pending string
}

func (s *Store) Begin(from string) error {
	if from == "" || s.Pending != "" {
		return fmt.Errorf("invalid begin")
	}
	if _, ok := s.Files[from]; !ok {
		return fmt.Errorf("missing source")
	}
	s.Pending = from
	return nil
}
func (s *Store) Finish(to string) error {
	from := s.Pending
	v, ok := s.Files[from]
	if from == "" || !ok || to == "" || to == from {
		return fmt.Errorf("invalid destination or source")
	}
	if _, ok := s.Files[to]; ok {
		return fmt.Errorf("destination occupied")
	}
	s.Files[to] = v
	delete(s.Files, from)
	s.Pending = ""
	return nil
}
func demo() (any, error) {
	s := Store{Files: map[string]string{"draft": "fictional"}}
	_ = s.Begin("draft")
	e := s.Finish("review")
	return s, e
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
