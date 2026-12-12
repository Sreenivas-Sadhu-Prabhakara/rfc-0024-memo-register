package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func closeState(queued int, outstanding bool) (string, error) {
	if queued < 0 {
		return "", fmt.Errorf("negative queue")
	}
	if queued > 0 || outstanding {
		return "DATA-WAIT", nil
	}
	return "CLS-WAIT", nil
}
func main() { s, _ := closeState(0, true); json.NewEncoder(os.Stdout).Encode(s) }
