package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func check(events []string) error {
	state := 0
	for _, e := range events {
		want := []string{"open", "allocate", "socket", "close"}
		if state >= len(want) || e != want[state] {
			return fmt.Errorf("unexpected %s at stage %d", e, state)
		}
		state++
	}
	if state != 4 {
		return fmt.Errorf("incomplete trace")
	}
	return nil
}
func main() { emit(check([]string{"open", "allocate", "socket", "close"}) == nil) }
