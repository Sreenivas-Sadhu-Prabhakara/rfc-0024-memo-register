package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Item struct{ Topic, Session string }

func move(items []Item, topic, expected, next string) ([]Item, error) {
	if topic == "" || expected == "" || next == "" {
		return nil, fmt.Errorf("empty input")
	}
	index := -1
	for i, v := range items {
		if v.Topic == topic {
			if index != -1 {
				return nil, fmt.Errorf("ambiguous target")
			}
			index = i
		}
	}
	if index < 0 || items[index].Session != expected {
		return nil, fmt.Errorf("missing or stale target")
	}
	out := append([]Item{}, items...)
	out[index].Session = next
	return out, nil
}
func demo() (any, error) {
	return move([]Item{{"Network Planning", "Monday afternoon"}}, "Network Planning", "Monday afternoon", "Tuesday evening")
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
