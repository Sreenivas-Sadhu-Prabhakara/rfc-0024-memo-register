package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Screen struct {
	Width, Height, Cursor int
	Control, Blank        bool
	Buffer                []byte
}

func newScreen(w, h int) (*Screen, error) {
	if w < 1 || w > 80 || h < 1 || h > 50 {
		return nil, fmt.Errorf("invalid size")
	}
	return &Screen{Width: w, Height: h, Buffer: []byte(strings.Repeat(" ", w*h))}, nil
}
func (s *Screen) write(text string, server bool) error {
	if s.Control != server {
		return fmt.Errorf("wrong owner")
	}
	if len(text) > len(s.Buffer)-s.Cursor {
		return fmt.Errorf("overflow")
	}
	for _, c := range []byte(text) {
		if c < 32 || c > 126 {
			return fmt.Errorf("nonprintable")
		}
	}
	copy(s.Buffer[s.Cursor:], text)
	s.Cursor += len(text)
	return nil
}
func (s *Screen) command(op string, pos int) error {
	switch op {
	case "transmit":
		s.Control = true
		return nil
	case "reset":
		s.Control = false
		return nil
	}
	if !s.Control {
		return fmt.Errorf("server lacks control")
	}
	switch op {
	case "cursor":
		if pos < 0 || pos > len(s.Buffer) {
			return fmt.Errorf("cursor bounds")
		}
		s.Cursor = pos
	case "blank":
		s.Blank = true
	case "unblank":
		s.Blank = false
	case "erase":
		for i := range s.Buffer {
			s.Buffer[i] = ' '
		}
		s.Cursor = 0
	case "local":
		if s.Cursor == len(s.Buffer) {
			return fmt.Errorf("cursor beyond screen")
		}
		s.Control = false
	default:
		return fmt.Errorf("unknown command")
	}
	return nil
}
func (s *Screen) view() string {
	if s.Blank {
		return ""
	}
	return string(s.Buffer)
}
func demo() (any, error) {
	s, e := newScreen(8, 2)
	if e != nil {
		return nil, e
	}
	if e = s.write("READY", false); e != nil {
		return nil, e
	}
	if e = s.command("transmit", 0); e != nil {
		return nil, e
	}
	if e = s.command("cursor", 8); e != nil {
		return nil, e
	}
	if e = s.write("JOB OK", true); e != nil {
		return nil, e
	}
	return struct {
		Text   string
		Cursor int
	}{s.view(), s.Cursor}, nil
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
