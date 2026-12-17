package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func window(capacity, offset, length int) (int, error) {
	if capacity < 0 || offset < 0 || offset > capacity {
		return 0, fmt.Errorf("invalid buffer")
	}
	if length <= 0 {
		return 0, nil
	}
	if length > capacity-offset {
		return 0, fmt.Errorf("buffer exceeded")
	}
	return length, nil
}
func main() { n, _ := window(64, 8, 24); emit(n) }
