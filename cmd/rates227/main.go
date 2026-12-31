package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
)

func goodput(records, size, ms int64) (string, error) {
	if records <= 0 || size <= 0 || ms <= 0 || records > 1000000000 || size > 1000000000 {
		return "", fmt.Errorf("invalid measurement")
	}
	num := new(big.Int).Mul(big.NewInt(records), big.NewInt(size))
	num.Mul(num, big.NewInt(8000))
	return new(big.Rat).SetFrac(num, big.NewInt(ms)).RatString(), nil
}
func demo() (any, error) { return goodput(509, 80, 20000) }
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
