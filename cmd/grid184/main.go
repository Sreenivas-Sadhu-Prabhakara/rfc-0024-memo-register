package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Grid struct {
	Width, Height, Levels int
	Cells                 []int
}

func create(w, h, levels int) (Grid, error) {
	if w < 1 || w > 64 || h < 1 || h > 64 || levels < 2 || levels > 256 {
		return Grid{}, fmt.Errorf("invalid dimensions")
	}
	return Grid{w, h, levels, make([]int, w*h)}, nil
}
func (g *Grid) Set(x, y, value int) error {
	if x < 0 || y < 0 || x >= g.Width || y >= g.Height || value < 0 || value >= g.Levels || len(g.Cells) != g.Width*g.Height {
		return fmt.Errorf("invalid update")
	}
	g.Cells[y*g.Width+x] = value
	return nil
}
func demo() (any, error) {
	g, e := create(3, 2, 4)
	if e != nil {
		return nil, e
	}
	e = g.Set(2, 1, 3)
	return g, e
}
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
