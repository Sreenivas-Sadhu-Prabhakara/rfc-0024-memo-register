package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func compare(capacity, reserved, used, demand int) (int, int, error) {
	if capacity < 0 || reserved < 0 || used < 0 || demand < 0 || reserved > capacity || used > reserved {
		return 0, 0, fmt.Errorf("invalid capacity")
	}
	fixed := min(demand, reserved-used)
	shared := min(demand, capacity-used)
	return fixed, shared, nil
}
func main() { a, b, _ := compare(100, 50, 10, 80); emit([]int{a, b}) }
