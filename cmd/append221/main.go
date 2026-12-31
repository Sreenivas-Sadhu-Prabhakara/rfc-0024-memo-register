package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Mailbox struct {
	Items map[int][][]byte
	Bytes map[int]int
}

func newBox() *Mailbox { return &Mailbox{map[int][][]byte{}, map[int]int{}} }
func (b *Mailbox) appendItem(id int, data []byte) error {
	if id < 0 || id > 255 || len(data) == 0 || len(data) > 4096 {
		return fmt.Errorf("invalid item")
	}
	if b.Bytes[id] > 16384-len(data) {
		return fmt.Errorf("quota")
	}
	b.Items[id] = append(b.Items[id], append([]byte{}, data...))
	b.Bytes[id] += len(data)
	return nil
}
func demo() (any, error) {
	b := newBox()
	if e := b.appendItem(0, []byte("fictional notice")); e != nil {
		return nil, e
	}
	return b.Bytes, nil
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
