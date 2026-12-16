package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func classify(kind string) (string, error) {
	switch kind {
	case "decision":
		return "recorded decision", nil
	case "proposal":
		return "requires review", nil
	case "observation":
		return "reported observation", nil
	default:
		return "", fmt.Errorf("unknown evidence kind")
	}
}
func main() { v, _ := classify("proposal"); emit(v) }
