package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func padding(bits, word int) (int, error) {
	if bits < 0 || word < 1 || word > 1024 {
		return 0, fmt.Errorf("invalid dimensions")
	}
	return (word - bits%word) % word, nil
}
func main() { p, _ := padding(32, 36); emit(map[string]int{"leader_padding_bits": p}) }
