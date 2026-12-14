package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func inspect(b []byte) (string, []byte, error) {
	if len(b) == 0 {
		return "", nil, fmt.Errorf("missing type")
	}
	names := []string{"bits", "ascii8", "ebcdic", "ascii7", "your-local", "my-local"}
	n := int(b[0])
	if n > 5 {
		return "", nil, fmt.Errorf("unknown type")
	}
	skip := 1
	if n >= 4 {
		if len(b) < 2 {
			return "", nil, fmt.Errorf("missing local type")
		}
		skip = 2
	}
	return names[n], append([]byte{}, b[skip:]...), nil
}
func main() { n, b, _ := inspect([]byte{1, 65}); emit([]string{n, string(b)}) }
