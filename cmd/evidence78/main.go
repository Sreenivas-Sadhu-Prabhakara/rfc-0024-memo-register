package main

import (
	"encoding/json"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Evidence struct{ Protocol, Conversion, Presentation bool }

func summary(e Evidence) []string {
	out := []string{}
	if !e.Protocol {
		out = append(out, "protocol")
	}
	if !e.Conversion {
		out = append(out, "conversion")
	}
	if !e.Presentation {
		out = append(out, "presentation")
	}
	return out
}
func main() { emit(summary(Evidence{true, false, false})) }
