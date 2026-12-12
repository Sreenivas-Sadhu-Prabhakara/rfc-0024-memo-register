package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
)

type Credit struct{ Bits uint64 }

func (c *Credit) Grant(n uint64) error {
	if n > math.MaxUint64-c.Bits {
		return fmt.Errorf("overflow")
	}
	c.Bits += n
	return nil
}
func (c *Credit) Send(n uint64) error {
	if n > c.Bits {
		return fmt.Errorf("insufficient credit")
	}
	c.Bits -= n
	return nil
}
func main() { c := Credit{}; c.Grant(128); c.Send(96); json.NewEncoder(os.Stdout).Encode(c) }
