package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func allocate(slots []string, destination string) (int, error) {
	if destination == "" {
		return -1, fmt.Errorf("empty destination")
	}
	for i, s := range slots {
		if s == "" {
			slots[i] = destination
			return i, nil
		}
	}
	return -1, fmt.Errorf("full")
}
func main() { s := make([]string, 2); allocate(s, "bank-api"); allocate(s, "cloud-worker"); emit(s) }
