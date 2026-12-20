package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Connection struct {
	Generation uint64
	Open       bool
}

func (c *Connection) Begin() error {
	if c.Open || c.Generation == ^uint64(0) {
		return fmt.Errorf("cannot begin")
	}
	c.Generation++
	c.Open = true
	return nil
}
func (c *Connection) Close(g uint64) bool {
	if !c.Open || g != c.Generation {
		return false
	}
	c.Open = false
	return true
}
func demo() (any, error) {
	c := Connection{}
	_ = c.Begin()
	old := c.Generation
	c.Close(old)
	_ = c.Begin()
	return map[string]any{"stale_close_accepted": c.Close(old), "connection": c}, nil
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
