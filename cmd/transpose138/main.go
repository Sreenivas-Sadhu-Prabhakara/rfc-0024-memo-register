package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func transpose(input string, widths, order []int) (string, error) {
	if len(input) > 4096 || len(widths) == 0 || len(order) != len(widths) {
		return "", fmt.Errorf("invalid dimensions")
	}
	for _, b := range []byte(input) {
		if b > 127 {
			return "", fmt.Errorf("not ASCII")
		}
	}
	sum := 0
	for _, w := range widths {
		if w <= 0 || w > len(input)-sum {
			return "", fmt.Errorf("invalid width")
		}
		sum += w
	}
	if sum != len(input) {
		return "", fmt.Errorf("unconsumed input")
	}
	seen := make([]bool, len(widths))
	for _, i := range order {
		if i < 0 || i >= len(widths) || seen[i] {
			return "", fmt.Errorf("not a permutation")
		}
		seen[i] = true
	}
	fields := []string{}
	pos := 0
	for _, w := range widths {
		fields = append(fields, input[pos:pos+w])
		pos += w
	}
	var out strings.Builder
	for _, i := range order {
		out.WriteString(fields[i])
	}
	return out.String(), nil
}

func demo() (any, error) { return transpose("ACCT0042USD000125", []int{8, 3, 6}, []int{1, 0, 2}) }
func main() {
	v, e := demo()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	if e = json.NewEncoder(os.Stdout).Encode(v); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
