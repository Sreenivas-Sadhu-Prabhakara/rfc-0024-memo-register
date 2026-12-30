package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type State struct {
	Credit             int64
	InFlight           int
	Pending, ReplySent bool
}

func (s *State) giveBack(n int64) error {
	if n < 0 || s.Pending {
		return fmt.Errorf("invalid or overlapping give-back")
	}
	if n > s.Credit {
		s.Credit = 0
	} else {
		s.Credit -= n
	}
	s.Pending = true
	return nil
}
func (s *State) send() error {
	if s.Pending || s.Credit < 1 {
		return fmt.Errorf("blocked")
	}
	s.Credit--
	s.InFlight++
	return nil
}
func (s *State) dataAck() error {
	if s.InFlight < 1 {
		return fmt.Errorf("no outstanding data")
	}
	s.InFlight--
	return nil
}
func (s *State) reply() (int64, error) {
	if !s.Pending || s.InFlight != 0 || s.ReplySent {
		return 0, fmt.Errorf("reply blocked")
	}
	s.ReplySent = true
	return s.Credit, nil
}
func (s *State) replyAck() error {
	if !s.ReplySent {
		return fmt.Errorf("no reply outstanding")
	}
	s.Pending = false
	s.ReplySent = false
	return nil
}
func main() {
	s := State{Credit: 8}
	if e := s.giveBack(3); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	v, e := s.reply()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	if e = json.NewEncoder(os.Stdout).Encode(struct{ Remaining int64 }{v}); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
