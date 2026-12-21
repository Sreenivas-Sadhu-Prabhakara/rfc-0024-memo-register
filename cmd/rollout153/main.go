package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Gate struct {
	Limit    int
	Allowed  map[string]bool
	Sessions map[int]string
	Next     int
}

func (g *Gate) Open(site string) (int, error) {
	if g.Limit < 0 || g.Limit > 1000 || site == "" || !g.Allowed[site] || len(g.Sessions) >= g.Limit || g.Next == int(^uint(0)>>1) {
		return 0, fmt.Errorf("admission denied")
	}
	if g.Sessions == nil {
		g.Sessions = map[int]string{}
	}
	g.Next++
	g.Sessions[g.Next] = site
	return g.Next, nil
}
func (g *Gate) Close(id int) error {
	if _, ok := g.Sessions[id]; !ok {
		return fmt.Errorf("unknown session")
	}
	delete(g.Sessions, id)
	return nil
}
func demo() (any, error) {
	g := Gate{Limit: 2, Allowed: map[string]bool{"pilot": true}}
	_, _ = g.Open("pilot")
	_, _ = g.Open("pilot")
	return g, nil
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
