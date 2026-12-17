package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func rechunk(bits string, width int) ([]string, string, error) {
	if len(bits) > 4096 || width < 1 || width > 64 {
		return nil, "", fmt.Errorf("invalid dimensions")
	}
	for _, b := range bits {
		if b != 48 && b != 49 {
			return nil, "", fmt.Errorf("not a bit string")
		}
	}
	out := []string{}
	for len(bits) >= width {
		out = append(out, bits[:width])
		bits = bits[width:]
	}
	return out, bits, nil
}
func main() {
	v, tail, _ := rechunk("000001010011", 3)
	emit(struct {
		Groups []string
		Tail   string
	}{v, tail})
}
