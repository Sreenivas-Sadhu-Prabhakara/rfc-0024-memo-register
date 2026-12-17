package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func canonical(s string) (string, error) {
	if len(s) < 1 || len(s) > 36 {
		return "", fmt.Errorf("length must be 1..36")
	}
	for _, b := range []byte(s) {
		if !((b >= 65 && b <= 90) || (b >= 97 && b <= 122) || (b >= 48 && b <= 57) || b == 32) {
			return "", fmt.Errorf("unsupported character")
		}
	}
	return strings.ToUpper(s), nil
}
func main() { s, _ := canonical("file number 1"); emit(s) }
