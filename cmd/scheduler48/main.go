package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Message struct {
	ID    string `json:"id"`
	Class string `json:"class"`
}

func schedule(in []Message) ([]Message, error) {
	if len(in) > 1000 {
		return nil, fmt.Errorf("maximum 1000 messages")
	}
	queues := map[string][]Message{"host": {}, "control": {}, "regular": {}}
	seen := map[string]bool{}
	for _, m := range in {
		if m.ID == "" || seen[m.ID] {
			return nil, fmt.Errorf("empty or duplicate ID")
		}
		if _, ok := queues[m.Class]; !ok {
			return nil, fmt.Errorf("unknown class")
		}
		seen[m.ID] = true
		queues[m.Class] = append(queues[m.Class], m)
	}
	out := []Message{}
	for _, class := range []string{"host", "control", "regular"} {
		out = append(out, queues[class]...)
	}
	return out, nil
}
func run(r io.Reader, w io.Writer) error {
	b, e := io.ReadAll(io.LimitReader(r, 65537))
	if e != nil {
		return e
	}
	if len(b) > 65536 {
		return fmt.Errorf("input exceeds 64 KiB")
	}
	var in []Message
	if e = json.Unmarshal(b, &in); e != nil {
		return e
	}
	out, e := schedule(in)
	if e != nil {
		return e
	}
	return json.NewEncoder(w).Encode(out)
}
func main() {
	if e := run(os.Stdin, os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
