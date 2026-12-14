package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func ready(notice, release int, hostReady []bool) (bool, error) {
	if notice < 0 || release < notice {
		return false, fmt.Errorf("invalid dates")
	}
	if release-notice < 7 || len(hostReady) == 0 {
		return false, nil
	}
	for _, v := range hostReady {
		if !v {
			return false, nil
		}
	}
	return true, nil
}
func main() { v, _ := ready(0, 7, []bool{true, true}); emit(v) }
