package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func decide(now, deadline int, criticism, accepted, approved bool) (string, error) {
	if deadline < 0 || now < 0 {
		return "", fmt.Errorf("invalid time")
	}
	if now <= deadline {
		return "review", nil
	}
	if criticism {
		return "stopped", nil
	}
	if !accepted {
		return "undecided", nil
	}
	if !approved {
		return "awaiting-authority", nil
	}
	return "publish", nil
}
func main() { s, _ := decide(11, 10, false, true, true); json.NewEncoder(os.Stdout).Encode(s) }
