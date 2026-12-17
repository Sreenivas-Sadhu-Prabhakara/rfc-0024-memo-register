package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Service struct {
	Socket                uint32
	SendSize, ReceiveSize uint8
}

func register(s []Service) error {
	seen := map[uint32]bool{}
	for _, v := range s {
		if v.Socket%2 == 0 || v.SendSize == 0 || v.ReceiveSize == 0 || seen[v.Socket] {
			return fmt.Errorf("invalid or ambiguous service")
		}
		seen[v.Socket] = true
	}
	return nil
}
func main() { emit(register([]Service{{1, 8, 8}}) == nil) }
