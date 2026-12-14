package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Pool struct{ Local, Transit, Remote int }

func (p *Pool) move(from, to string) error {
	a := map[string]*int{"local": &p.Local, "transit": &p.Transit, "remote": &p.Remote}
	if a[from] == nil || a[to] == nil || from == to || *a[from] <= 0 {
		return fmt.Errorf("invalid transfer")
	}
	*a[from]--
	*a[to]++
	return nil
}
func main() { p := Pool{Local: 2}; p.move("local", "transit"); p.move("transit", "remote"); emit(p) }
