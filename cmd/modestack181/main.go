package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Mode struct{ Brightness, Texture int }
type Stack struct {
	Current Mode
	Saved   []Mode
}

func (s *Stack) Set(m Mode) error {
	if m.Brightness < 0 || m.Brightness > 15 || m.Texture < 0 || m.Texture > 3 {
		return fmt.Errorf("invalid mode")
	}
	s.Current = m
	return nil
}
func (s *Stack) Push() error {
	if len(s.Saved) >= 32 {
		return fmt.Errorf("stack full")
	}
	s.Saved = append(s.Saved, s.Current)
	return nil
}
func (s *Stack) Pop() error {
	if len(s.Saved) == 0 {
		return fmt.Errorf("stack empty")
	}
	s.Current = s.Saved[len(s.Saved)-1]
	s.Saved = s.Saved[:len(s.Saved)-1]
	return nil
}
func demo() (any, error) {
	s := Stack{Current: Mode{10, 1}}
	_ = s.Push()
	_ = s.Set(Mode{4, 2})
	_ = s.Pop()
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
