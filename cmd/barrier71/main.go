package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Recovery struct{ Draining, Outstanding, Returned bool }

func (s *Recovery) Apply(e string) error {
	switch e {
	case "error":
		if s.Draining {
			return fmt.Errorf("already draining")
		}
		s.Draining = true
		s.Returned = false
	case "rfnm":
		if !s.Outstanding {
			return fmt.Errorf("no outstanding message")
		}
		s.Outstanding = false
	case "ret":
		if !s.Draining || s.Outstanding {
			return fmt.Errorf("not clear")
		}
		s.Returned = true
	case "allocate":
		if !s.Draining || !s.Returned {
			return fmt.Errorf("barrier incomplete")
		}
		s.Draining = false
		s.Returned = false
	default:
		return fmt.Errorf("unknown event")
	}
	return nil
}
func main() {
	s := Recovery{Outstanding: true}
	for _, e := range []string{"error", "rfnm", "ret", "allocate"} {
		s.Apply(e)
	}
	emit(s)
}
