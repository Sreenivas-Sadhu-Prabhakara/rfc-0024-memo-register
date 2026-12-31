package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

func availability(day time.Weekday, minute int) (string, error) {
	if day < time.Sunday || day > time.Saturday || minute < 0 || minute >= 1440 {
		return "", fmt.Errorf("invalid time")
	}
	if day == time.Sunday || day == time.Saturday {
		return "irregular", nil
	}
	start := 300
	if day == time.Tuesday {
		start = 480
	}
	if (minute >= start && minute < 720) || (minute >= 780 && minute < 1080) {
		return "regular", nil
	}
	if minute >= 1080 && minute < 1320 {
		return "irregular", nil
	}
	return "closed", nil
}
func demo() (any, error) { return availability(time.Tuesday, 420) }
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
