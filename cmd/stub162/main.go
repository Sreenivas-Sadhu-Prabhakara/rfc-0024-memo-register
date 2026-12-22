package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Step struct{ Request, Response string }
type Stub struct {
	Steps    []Step
	Position int
}

func (s *Stub) Exchange(request string) (string, error) {
	if s.Position < 0 || s.Position >= len(s.Steps) {
		return "", fmt.Errorf("script exhausted")
	}
	step := s.Steps[s.Position]
	if request != step.Request {
		return "", fmt.Errorf("unexpected request")
	}
	s.Position++
	return step.Response, nil
}
func demo() (any, error) { s := Stub{Steps: []Step{{"status", "ready"}}}; return s.Exchange("status") }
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
