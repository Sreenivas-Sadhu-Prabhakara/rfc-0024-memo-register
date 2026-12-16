package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }
func budget(total, discussion int, talks []int) (int, error) {
	if total < 0 || total > 1440 || discussion < 0 || discussion > total {
		return 0, fmt.Errorf("invalid budget")
	}
	used := discussion
	for _, n := range talks {
		if n <= 0 || n > total || used > total-n {
			return 0, fmt.Errorf("overbooked")
		}
		used += n
	}
	return total - used, nil
}
func main() { v, _ := budget(960, 180, []int{120, 120}); emit(v) }
