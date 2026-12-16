package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Session struct {
	Announced bool
	Closed    bool
}

func (s *Session) event(e string) (string, error) {
	if s.Closed {
		return "", fmt.Errorf("already closed")
	}
	switch e {
	case "socket":
		s.Announced = true
		return "socket-known", nil
	case "close":
		s.Closed = true
		if s.Announced {
			return "bootstrap-accepted", nil
		}
		return "refused", nil
	default:
		return "", fmt.Errorf("unknown event")
	}
}
func main() { s := Session{}; s.event("socket"); v, _ := s.event("close"); emit(v) }
