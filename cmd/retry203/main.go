package main

import (
	"encoding/json"
	"fmt"
	"hash/crc32"
	"os"
	"strings"
)

type Message struct{ ID, Body string }
type Result struct {
	Delivered []string
	Attempts  int
}

func simulate(messages []Message, faults []string, budget int) (Result, error) {
	r := Result{Delivered: []string{}}
	if budget < 1 || budget > 100 || len(messages) > 100 || len(faults) > 10000 {
		return r, fmt.Errorf("invalid limits")
	}
	ids := map[string]bool{}
	for _, m := range messages {
		if strings.TrimSpace(m.ID) == "" || ids[m.ID] || len(m.Body) > 1024 {
			return r, fmt.Errorf("invalid message")
		}
		ids[m.ID] = true
	}
	for _, f := range faults {
		if f != "ok" && f != "lost" && f != "corrupt" && f != "ack-lost" {
			return r, fmt.Errorf("invalid fault")
		}
	}
	seen := map[string]bool{}
	for _, m := range messages {
		acked := false
		for a := 0; a < budget; a++ {
			f := "ok"
			if r.Attempts < len(faults) {
				f = faults[r.Attempts]
			}
			r.Attempts++
			if f == "lost" {
				continue
			}
			body := []byte(m.Body)
			sum := crc32.ChecksumIEEE(body)
			if f == "corrupt" {
				body = append(body, 0xff)
			}
			if crc32.ChecksumIEEE(body) != sum {
				continue
			}
			if !seen[m.ID] {
				seen[m.ID] = true
				r.Delivered = append(r.Delivered, m.ID)
			}
			if f != "ack-lost" {
				acked = true
				break
			}
		}
		if !acked {
			return r, fmt.Errorf("acknowledgement not observed for %s", m.ID)
		}
	}
	return r, nil
}
func demo() (any, error) {
	return simulate([]Message{{"payment-demo-1", "100"}, {"payment-demo-2", "200"}}, []string{"lost", "ack-lost", "ok", "ok"}, 3)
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
