package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func allow(open bool, bits int) error {
	if !open {
		return fmt.Errorf("connection not open")
	}
	if bits < 0 {
		return fmt.Errorf("negative credit")
	}
	return nil
}
func main() { emit(allow(true, 32) == nil) }
