package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Point struct{ X, Y int }
type Kept struct {
	Point          Point
	RejectedBefore int
}
type Result struct {
	Points           []Kept
	TrailingRejected int
}

func filter(points []Point, w int) (Result, error) {
	out := Result{Points: []Kept{}}
	if w < 0 || w > 65535 || len(points) > 4096 {
		return out, fmt.Errorf("invalid bounds")
	}
	for _, p := range points {
		if p.X < 0 || p.X > 65535 || p.Y < 0 || p.Y > 65535 {
			return out, fmt.Errorf("invalid coordinate")
		}
	}
	abs := func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}
	skipped := 0
	for _, p := range points {
		if len(out.Points) == 0 || abs(p.X-out.Points[len(out.Points)-1].Point.X) >= w || abs(p.Y-out.Points[len(out.Points)-1].Point.Y) >= w {
			out.Points = append(out.Points, Kept{p, skipped})
			skipped = 0
		} else {
			skipped++
		}
	}
	out.TrailingRejected = skipped
	return out, nil
}
func demo() (any, error) {
	return filter([]Point{{100, 100}, {101, 101}, {103, 100}, {103, 101}, {105, 104}}, 3)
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
