package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Endpoint struct {
	User     string `json:"user"`
	Instance string `json:"instance"`
}

func match(a, b Endpoint, scope string) (bool, error) {
	if a.User == "" || b.User == "" {
		return false, fmt.Errorf("user required")
	}
	switch scope {
	case "user":
		return a.User == b.User, nil
	case "instance":
		if a.Instance == "" || b.Instance == "" {
			return false, fmt.Errorf("instance required")
		}
		return a.User == b.User && a.Instance == b.Instance, nil
	}
	return false, fmt.Errorf("scope must be user or instance")
}
func main() {
	a, b := Endpoint{"alice", "worker-1"}, Endpoint{"alice", "worker-2"}
	u, _ := match(a, b, "user")
	i, _ := match(a, b, "instance")
	json.NewEncoder(os.Stdout).Encode(map[string]bool{"same_user": u, "same_instance": i})
}
