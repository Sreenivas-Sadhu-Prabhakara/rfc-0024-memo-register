package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func triage(kind string, frozen bool) (string, error) {
	switch kind {
	case "major-design":
		return "review-exception", nil
	case "extension":
		return "review-extension", nil
	case "efficiency", "ease":
		if frozen {
			return "defer", nil
		}
		return "review", nil
	default:
		return "", fmt.Errorf("unknown change type")
	}
}
func main() { v, _ := triage("efficiency", true); emit(v) }
