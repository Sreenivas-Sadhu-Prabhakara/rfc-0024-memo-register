package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Evidence struct {
	Builder, Reviewer string
	Passed            bool
}

func audit(e Evidence) (bool, error) {
	if e.Builder == "" || e.Reviewer == "" {
		return false, fmt.Errorf("missing identity")
	}
	return e.Builder != e.Reviewer && e.Passed, nil
}
func main() { v, _ := audit(Evidence{"team-a", "team-b", true}); emit(v) }
