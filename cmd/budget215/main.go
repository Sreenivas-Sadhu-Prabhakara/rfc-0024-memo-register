package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
)

type Budget struct {
	RequiredWords int64
	Fits          bool
}

func budget(terminals, code, buffer, connection int64) (Budget, error) {
	if terminals < 0 || terminals > 64 || code < 0 || buffer < 0 || connection < 0 {
		return Budget{}, fmt.Errorf("invalid input")
	}
	if connection > math.MaxInt64/2 {
		return Budget{}, fmt.Errorf("overflow")
	}
	per := connection * 2
	if buffer > math.MaxInt64-per {
		return Budget{}, fmt.Errorf("overflow")
	}
	per += buffer
	if terminals != 0 && per > (math.MaxInt64-code)/terminals {
		return Budget{}, fmt.Errorf("overflow")
	}
	total := code + terminals*per
	return Budget{total, total <= 8192}, nil
}
func demo() (any, error) { return budget(64, 4096, 32, 16) }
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
