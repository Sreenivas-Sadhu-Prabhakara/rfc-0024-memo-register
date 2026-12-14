package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Pair struct{ Send, Receive string }

func match(s, r Pair) bool { return s.Send != "" && s.Receive != "" && s == r }
func transfer(s, r Pair, payload []byte) ([]byte, error) {
	if !match(s, r) {
		return nil, fmt.Errorf("no rendezvous")
	}
	return append([]byte{}, payload...), nil
}
func main() { v, _ := transfer(Pair{"s", "r"}, Pair{"s", "r"}, []byte("ok")); emit(string(v)) }
