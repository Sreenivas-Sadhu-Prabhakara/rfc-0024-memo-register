package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Piece struct{ Slope, Intercept int64 }

func evaluate(left, right Piece, a, x int64) (int64, error) {
	for _, v := range []int64{left.Slope, left.Intercept, right.Slope, right.Intercept, a, x} {
		if v < -1000000 || v > 1000000 {
			return 0, fmt.Errorf("out of bounds")
		}
	}
	l := left.Slope*a + left.Intercept
	rr := right.Slope*a + right.Intercept
	if l != rr {
		return 0, fmt.Errorf("boundary disagrees")
	}
	if x <= a {
		return left.Slope*x + left.Intercept, nil
	}
	return right.Slope*x + right.Intercept, nil
}
func demo() (any, error) { return evaluate(Piece{1, 0}, Piece{0, 10}, 10, 11) }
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
