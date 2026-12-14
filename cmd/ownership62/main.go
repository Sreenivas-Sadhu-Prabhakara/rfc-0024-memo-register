package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Port struct {
	Owner      string
	Generation uint64
}

func (p *Port) handoff(actor, next string, g uint64) error {
	if actor == "" || next == "" || actor != p.Owner || g != p.Generation || g == ^uint64(0) {
		return fmt.Errorf("stale or unauthorized handoff")
	}
	p.Owner = next
	p.Generation++
	return nil
}
func main() { p := Port{"worker-a", 0}; p.handoff("worker-a", "worker-b", 0); emit(p) }
