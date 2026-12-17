package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Operation struct {
	Pending bool
	Code    int
}

func (o *Operation) step(e string) error {
	switch e {
	case "start":
		if o.Pending {
			return fmt.Errorf("already pending")
		}
		o.Pending = true
		o.Code = 0
	case "timeout":
		if !o.Pending {
			return fmt.Errorf("not pending")
		}
		o.Code = 252
	case "complete":
		if !o.Pending {
			return fmt.Errorf("not pending")
		}
		o.Pending = false
		o.Code = 0
	default:
		return fmt.Errorf("unknown event")
	}
	return nil
}
func main() { o := Operation{}; o.step("start"); o.step("timeout"); emit(o) }
