package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func resolve(name string, entries map[string]string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("missing name")
	}
	v, ok := entries[name]
	if !ok || v == "" {
		return "", fmt.Errorf("unresolved name")
	}
	return v, nil
}
func main() { v, _ := resolve("bank-api", map[string]string{"bank-api": "sandbox-endpoint"}); emit(v) }
