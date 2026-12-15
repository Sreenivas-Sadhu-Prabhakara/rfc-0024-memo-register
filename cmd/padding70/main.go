package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func low(w uint64) (uint64, error) {
	if w == 0 {
		return 0, fmt.Errorf("zero word")
	}
	return w & (^w + 1), nil
}
func main() { v, _ := low(40); emit(v) }
