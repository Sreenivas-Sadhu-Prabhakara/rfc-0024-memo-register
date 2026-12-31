package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Store struct {
	Rows  map[string]string
	Index map[string]map[string]bool
}

func newStore() *Store { return &Store{map[string]string{}, map[string]map[string]bool{}} }
func (s *Store) put(id, state string) error {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(state) == "" {
		return fmt.Errorf("blank")
	}
	old, exists := s.Rows[id]
	if !exists && len(s.Rows) >= 1000 {
		return fmt.Errorf("limit")
	}
	if exists {
		delete(s.Index[old], id)
	}
	s.Rows[id] = state
	if s.Index[state] == nil {
		s.Index[state] = map[string]bool{}
	}
	s.Index[state][id] = true
	return nil
}
func (s *Store) query(state string) []string {
	out := []string{}
	for id := range s.Index[state] {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}
func demo() (any, error) {
	s := newStore()
	s.put("payment-demo-1", "pending")
	s.put("payment-demo-2", "settled")
	return s.query("pending"), nil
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
