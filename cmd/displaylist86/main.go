package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Lists map[uint16][]uint16

func validate(l Lists, root uint16) error {
	active := map[uint16]bool{}
	done := map[uint16]bool{}
	var visit func(uint16, int) error
	visit = func(n uint16, depth int) error {
		if depth > 64 || active[n] {
			return fmt.Errorf("cycle or depth limit")
		}
		if done[n] {
			return nil
		}
		calls, ok := l[n]
		if !ok {
			return fmt.Errorf("missing list")
		}
		active[n] = true
		for _, c := range calls {
			if e := visit(c, depth+1); e != nil {
				return e
			}
		}
		active[n] = false
		done[n] = true
		return nil
	}
	return visit(root, 0)
}
func main() { emit(validate(Lists{0: {1}, 1: {}}, 0) == nil) }
