package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Event struct{ Date, Weekday string }

func lint(es []Event) ([]string, error) {
	out := []string{}
	if len(es) > 1000 {
		return nil, fmt.Errorf("limit")
	}
	valid := map[string]bool{}
	for d := time.Sunday; d <= time.Saturday; d++ {
		valid[d.String()] = true
	}
	for _, e := range es {
		d, err := time.Parse("2006-01-02", e.Date)
		if err != nil || !valid[e.Weekday] {
			return nil, fmt.Errorf("invalid date or weekday")
		}
		if d.Weekday().String() != e.Weekday {
			out = append(out, e.Date+": expected "+d.Weekday().String()+", recorded "+e.Weekday)
		}
	}
	return out, nil
}
func demo() (any, error) { return lint([]Event{{"1971-10-14", "Wednesday"}}) }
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
