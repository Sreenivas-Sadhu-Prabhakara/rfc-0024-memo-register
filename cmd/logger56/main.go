package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func trace(n, m uint32) ([]string, error) {
	if n == 0 || m == 0 || n%2 != 0 || m%2 != 0 || n == ^uint32(0) || m == ^uint32(0) {
		return nil, fmt.Errorf("require positive even receive sockets")
	}
	return []string{fmt.Sprintf("bootstrap %d -> remote:0", n+1), "accept then close bootstrap", fmt.Sprintf("callback %d -> local:%d", m+1, n), fmt.Sprintf("forward %d -> remote:%d", n+1, m), "activate handlers", "close both data links"}, nil
}
func main() { s, _ := trace(2, 4); json.NewEncoder(os.Stdout).Encode(s) }
