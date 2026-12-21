package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type State struct{ Data, Init bool }

func (s *State) Apply(event string) error {
	switch event {
	case "DATA":
		if s.Data {
			return fmt.Errorf("duplicate data")
		}
		s.Data = true
	case "INIT":
		if s.Init {
			return fmt.Errorf("duplicate init")
		}
		s.Init = true
	default:
		return fmt.Errorf("unknown event")
	}
	return nil
}
func (s State) Ready() bool { return s.Data && s.Init }
func demo() (any, error) {
	s := State{}
	_ = s.Apply("INIT")
	_ = s.Apply("DATA")
	return map[string]any{"ready": s.Ready(), "state": s}, nil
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
