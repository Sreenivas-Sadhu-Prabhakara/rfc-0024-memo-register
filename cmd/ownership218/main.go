package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Interval int
	Status   bool
}

func (c *Config) update(actor, key string, value int) error {
	if actor != "host" && actor != "ncc" {
		return fmt.Errorf("unknown actor")
	}
	next := *c
	switch key {
	case "interval":
		if value < 1 || value > 3600 {
			return fmt.Errorf("invalid interval")
		}
		next.Interval = value
	case "status":
		if actor != "ncc" {
			return fmt.Errorf("denied")
		}
		if value != 0 && value != 1 {
			return fmt.Errorf("invalid status")
		}
		next.Status = value == 1
	default:
		return fmt.Errorf("unknown key")
	}
	*c = next
	return nil
}
func demo() (any, error) {
	c := Config{10, true}
	if e := c.update("host", "interval", 20); e != nil {
		return nil, e
	}
	return c, nil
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
