package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func apply(text, old, replacement string) (string, error) {
	if old == "" || strings.Count(text, old) != 1 {
		return "", fmt.Errorf("expected one exact match")
	}
	return strings.Replace(text, old, replacement, 1), nil
}
func main() { s, _ := apply("command: RTS (1.)", "RTS (1.)", "STR (1.)"); emit(s) }
