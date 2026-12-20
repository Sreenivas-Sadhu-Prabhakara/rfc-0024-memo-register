package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func encode(payload string, total int) (string, error) {
	if len(payload) != 32 || total < 32 || total > 128 {
		return "", fmt.Errorf("invalid dimensions")
	}
	for _, b := range payload {
		if b != '0' && b != '1' {
			return "", fmt.Errorf("invalid bit")
		}
	}
	return payload + strings.Repeat("0", total-32), nil
}
func decode(bits string) (string, error) {
	if len(bits) < 32 || len(bits) > 128 {
		return "", fmt.Errorf("invalid dimensions")
	}
	for i, b := range bits {
		if b != '0' && b != '1' || i >= 32 && b != '0' {
			return "", fmt.Errorf("invalid payload or filler")
		}
	}
	return bits[:32], nil
}
func demo() (any, error) { return encode("00001010000000000000000000000001", 72) }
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
