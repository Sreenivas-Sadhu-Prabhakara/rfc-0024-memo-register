package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Attention struct {
	Device, Kind string
	Data         []int
}

func validate(a Attention) error {
	if a.Device == "" {
		return fmt.Errorf("missing device")
	}
	switch a.Kind {
	case "button":
		if len(a.Data) != 1 || a.Data[0] < 0 || a.Data[0] > 255 {
			return fmt.Errorf("invalid button")
		}
	case "position":
		if len(a.Data) != 2 && len(a.Data) != 3 {
			return fmt.Errorf("invalid dimensions")
		}
		for _, v := range a.Data {
			if v < 0 || v > 65535 {
				return fmt.Errorf("coordinate bound")
			}
		}
	case "item":
		if len(a.Data) != 1 || a.Data[0] < 0 || a.Data[0] > 65535 {
			return fmt.Errorf("invalid item")
		}
	default:
		return fmt.Errorf("unknown kind")
	}
	return nil
}
func demo() (any, error) {
	a := Attention{"fictional-tablet", "position", []int{100, 200}}
	return a, validate(a)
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
