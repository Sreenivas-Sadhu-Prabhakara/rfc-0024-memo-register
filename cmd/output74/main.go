package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func enabled(mask byte, class int) (bool, error) {
	if class < 1 || class > 3 {
		return false, fmt.Errorf("invalid class")
	}
	return mask&(byte(0x80)>>uint(class-1)) == 0, nil
}
func main() { v, _ := enabled(0x60, 1); emit(v) }
