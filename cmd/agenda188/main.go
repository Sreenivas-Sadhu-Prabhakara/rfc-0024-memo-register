package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Topic struct {
	ID        string
	Tentative bool
}
type Audit struct {
	Confirmed          int
	Tentative          []string
	MissingAttachments []string
}

func audit(ts []Topic, attachments map[string]bool) (Audit, error) {
	v := Audit{Tentative: []string{}, MissingAttachments: []string{}}
	seen := map[string]bool{}
	for _, t := range ts {
		if t.ID == "" || seen[t.ID] {
			return Audit{}, fmt.Errorf("invalid topic")
		}
		seen[t.ID] = true
		if t.Tentative {
			v.Tentative = append(v.Tentative, t.ID)
		} else {
			v.Confirmed++
		}
		if !attachments[t.ID] {
			v.MissingAttachments = append(v.MissingAttachments, t.ID)
		}
	}
	return v, nil
}
func demo() (any, error) {
	return audit([]Topic{{"overview", false}, {"experiments", true}}, map[string]bool{"overview": true})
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
