package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func pixel(fraction uint16, count uint32) (uint32, error) {
	if count < 1 || count > 65536 {
		return 0, fmt.Errorf("invalid resolution")
	}
	return uint32(uint64(fraction) * uint64(count) / 65536), nil
}
func demo() (any, error) {
	v, e := pixel(32768, 1920)
	return map[string]uint32{"half_screen_pixel": v}, e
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
