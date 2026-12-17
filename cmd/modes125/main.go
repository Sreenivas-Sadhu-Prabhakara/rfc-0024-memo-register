package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func emit(v any) { json.NewEncoder(os.Stdout).Encode(v) }

type Modes struct {
	Color  string
	Dashed bool
}

func apply(m Modes, mode, value string, colorSupported, dashSupported bool) (Modes, error) {
	switch mode {
	case "color":
		if value == "" {
			return m, fmt.Errorf("empty color")
		}
		if colorSupported {
			m.Color = value
		}
	case "dash":
		if value != "on" && value != "off" {
			return m, fmt.Errorf("invalid dash")
		}
		if dashSupported {
			m.Dashed = value == "on"
		}
	default:
		return m, fmt.Errorf("unknown mode")
	}
	return m, nil
}
func main() { m, _ := apply(Modes{"white", false}, "color", "red", false, true); emit(m) }
