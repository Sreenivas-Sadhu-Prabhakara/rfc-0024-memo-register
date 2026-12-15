package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func decision(necessary bool, samples int) (string, error) {
	if samples < 0 {
		return "", fmt.Errorf("negative sample count")
	}
	if necessary {
		return "review-necessity", nil
	}
	if samples == 0 {
		return "gather-operational-evidence", nil
	}
	return "review-with-evidence", nil
}
func main() { v, _ := decision(false, 0); emit(v) }
