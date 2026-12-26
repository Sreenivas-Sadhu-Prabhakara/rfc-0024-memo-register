package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Edge struct{ From, To string }

func cycle(nodes []string, edges []Edge) ([]string, error) {
	if len(nodes) > 256 || len(edges) > 4096 {
		return nil, fmt.Errorf("too large")
	}
	adj := map[string][]string{}
	for _, n := range nodes {
		if strings.TrimSpace(n) == "" {
			return nil, fmt.Errorf("blank node")
		}
		if _, ok := adj[n]; ok {
			return nil, fmt.Errorf("duplicate node")
		}
		adj[n] = []string{}
	}
	for _, e := range edges {
		if _, ok := adj[e.From]; !ok {
			return nil, fmt.Errorf("unknown source")
		}
		if _, ok := adj[e.To]; !ok {
			return nil, fmt.Errorf("unknown target")
		}
		adj[e.From] = append(adj[e.From], e.To)
	}
	state := map[string]int{}
	stack := []string{}
	found := []string{}
	var visit func(string) bool
	visit = func(n string) bool {
		state[n] = 1
		stack = append(stack, n)
		for _, v := range adj[n] {
			if state[v] == 1 {
				for i, x := range stack {
					if x == v {
						found = append(append([]string{}, stack[i:]...), v)
						return true
					}
				}
			}
			if state[v] == 0 && visit(v) {
				return true
			}
		}
		stack = stack[:len(stack)-1]
		state[n] = 2
		return false
	}
	for _, n := range nodes {
		if state[n] == 0 && visit(n) {
			break
		}
	}
	return found, nil
}
func demo() (any, error) {
	return cycle([]string{"client-send", "server-send"}, []Edge{{"client-send", "server-send"}, {"server-send", "client-send"}})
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
