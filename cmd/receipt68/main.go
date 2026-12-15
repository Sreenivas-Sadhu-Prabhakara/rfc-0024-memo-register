package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type State struct {
	Pending  bool
	Paused   bool
	Attempts int
}

func (s *State) Apply(event string) error {
	switch event {
	case "send":
		if s.Pending || s.Paused {
			return fmt.Errorf("cannot send")
		}
		s.Pending = true
		s.Attempts++
	case "continue":
		if !s.Pending && !s.Paused {
			return fmt.Errorf("unexpected acknowledgment")
		}
		s.Pending = false
		s.Paused = false
	case "cease":
		if !s.Pending {
			return fmt.Errorf("unexpected acknowledgment")
		}
		s.Pending = false
		s.Paused = true
	case "repeat", "timeout":
		if !s.Pending {
			return fmt.Errorf("nothing retained")
		}
		if s.Attempts >= 3 {
			return fmt.Errorf("retry budget exhausted")
		}
		s.Attempts++
	default:
		return fmt.Errorf("unknown event")
	}
	return nil
}
func main() {
	s := State{}
	s.Apply("send")
	s.Apply("repeat")
	s.Apply("cease")
	json.NewEncoder(os.Stdout).Encode(s)
}
