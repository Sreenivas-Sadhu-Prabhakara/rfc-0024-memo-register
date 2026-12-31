package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Button struct {
	ID             string
	X0, Y0, X1, Y1 int
}

func hit(bs []Button, x, y int) (string, error) {
	if x < 0 || x >= 1000 || y < 0 || y >= 1000 || len(bs) > 100 {
		return "", fmt.Errorf("bounds")
	}
	seen := map[string]bool{}
	for _, b := range bs {
		if strings.TrimSpace(b.ID) == "" || seen[b.ID] || b.X0 < 0 || b.Y0 < 0 || b.X1 > 1000 || b.Y1 > 1000 || b.X0 >= b.X1 || b.Y0 >= b.Y1 {
			return "", fmt.Errorf("invalid button")
		}
		seen[b.ID] = true
	}
	for i, a := range bs {
		for _, b := range bs[i+1:] {
			if a.X0 < b.X1 && b.X0 < a.X1 && a.Y0 < b.Y1 && b.Y0 < a.Y1 {
				return "", fmt.Errorf("overlap")
			}
		}
	}
	for _, b := range bs {
		if x >= b.X0 && x < b.X1 && y >= b.Y0 && y < b.Y1 {
			return b.ID, nil
		}
	}
	return "", nil
}
func demo() (any, error) {
	return hit([]Button{{"CONNECT-DEMO", 0, 0, 100, 100}, {"CLOSE-DEMO", 100, 0, 200, 100}}, 25, 25)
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
