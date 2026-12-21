package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Queue struct {
	MaxMessages, MaxBits int
	Messages             []string
	Bits                 int
}

func (q *Queue) Put(bits string) error {
	if q.MaxMessages < 0 || q.MaxMessages > 1000 || q.MaxBits < 0 || q.MaxBits > 65536 {
		return fmt.Errorf("invalid limits")
	}
	for _, b := range bits {
		if b != '0' && b != '1' {
			return fmt.Errorf("invalid bit")
		}
	}
	if len(q.Messages) >= q.MaxMessages || len(bits) > q.MaxBits-q.Bits {
		return fmt.Errorf("full")
	}
	q.Messages = append(q.Messages, bits)
	q.Bits += len(bits)
	return nil
}
func (q *Queue) Take() (string, error) {
	if len(q.Messages) == 0 {
		return "", fmt.Errorf("empty")
	}
	s := q.Messages[0]
	q.Messages = q.Messages[1:]
	q.Bits -= len(s)
	return s, nil
}
func demo() (any, error) {
	q := Queue{MaxMessages: 2, MaxBits: 8}
	_ = q.Put("1010")
	_ = q.Put("11")
	return q, nil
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
