package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Entry struct {
	Service    string
	Socket     uint32
	Generation uint64
}
type Directory struct {
	Next    uint64
	Entries map[uint32]Entry
}

func (d *Directory) Register(service string, socket uint32) (Entry, error) {
	if service == "" || d.Next == ^uint64(0) {
		return Entry{}, fmt.Errorf("invalid service or generation exhausted")
	}
	if _, ok := d.Entries[socket]; ok {
		return Entry{}, fmt.Errorf("socket occupied")
	}
	if d.Entries == nil {
		d.Entries = map[uint32]Entry{}
	}
	d.Next++
	e := Entry{service, socket, d.Next}
	d.Entries[socket] = e
	return e, nil
}
func (d *Directory) Resolve(e Entry) bool {
	current, ok := d.Entries[e.Socket]
	return ok && current == e
}
func (d *Directory) Release(e Entry) error {
	if !d.Resolve(e) {
		return fmt.Errorf("stale registration")
	}
	delete(d.Entries, e.Socket)
	return nil
}

func demo() (any, error) {
	d := Directory{}
	a, _ := d.Register("payments", 7)
	_ = d.Release(a)
	b, _ := d.Register("payments", 7)
	return map[string]any{"stale_resolves": d.Resolve(a), "current": b}, nil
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
