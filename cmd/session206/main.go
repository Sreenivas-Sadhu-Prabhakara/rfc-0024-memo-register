package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Session struct {
	State                string
	Used, RemoteLoggedIn bool
}

func newSession() Session { return Session{State: "disconnected"} }
func (s *Session) apply(event string) error {
	next := *s
	switch event {
	case "connect":
		if s.State != "disconnected" || s.Used {
			return fmt.Errorf("cannot connect")
		}
		next.State = "attached"
		next.Used = true
	case "login":
		if s.State != "attached" || s.RemoteLoggedIn {
			return fmt.Errorf("cannot login")
		}
		next.RemoteLoggedIn = true
	case "escape":
		if s.State != "attached" {
			return fmt.Errorf("cannot escape")
		}
		next.State = "detached"
	case "resume":
		if s.State != "detached" {
			return fmt.Errorf("cannot resume")
		}
		next.State = "attached"
	case "logout":
		if s.State != "attached" || !s.RemoteLoggedIn {
			return fmt.Errorf("cannot logout")
		}
		next.RemoteLoggedIn = false
	case "disconnect":
		if s.State != "attached" && s.State != "detached" {
			return fmt.Errorf("cannot disconnect")
		}
		next.State = "disconnected"
	default:
		return fmt.Errorf("unknown event")
	}
	*s = next
	return nil
}
func demo() (any, error) {
	s := newSession()
	for _, e := range []string{"connect", "login", "escape", "resume", "disconnect"} {
		if err := s.apply(e); err != nil {
			return nil, err
		}
	}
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
