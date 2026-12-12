package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Decision struct {
	Kind  string
	Retry bool
}

func classify(valid, capacity, accepted bool) Decision {
	if !valid {
		return Decision{"protocol-error", false}
	}
	if !capacity {
		return Decision{"resource-overflow", true}
	}
	if !accepted {
		return Decision{"refused", false}
	}
	return Decision{"accepted", false}
}
func backoff(attempt int) (int, error) {
	if attempt < 0 || attempt > 6 {
		return 0, fmt.Errorf("retry budget exhausted")
	}
	return 1 << attempt, nil
}
func main() { json.NewEncoder(os.Stdout).Encode(classify(true, false, true)) }
