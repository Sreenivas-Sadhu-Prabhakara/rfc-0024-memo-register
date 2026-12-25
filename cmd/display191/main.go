package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Item struct {
	Text   string
	Hidden bool
}
type Display map[string]Item

func (d Display) Add(id, text string) error {
	if d == nil || id == "" {
		return fmt.Errorf("invalid display or ID")
	}
	if _, ok := d[id]; ok {
		return fmt.Errorf("duplicate")
	}
	d[id] = Item{Text: text}
	return nil
}
func (d Display) Hide(id string, hide bool) error {
	v, ok := d[id]
	if !ok {
		return fmt.Errorf("missing item")
	}
	v.Hidden = hide
	d[id] = v
	return nil
}
func (d Display) Replace(id, text string) error {
	v, ok := d[id]
	if !ok {
		return fmt.Errorf("missing item")
	}
	v.Text = text
	d[id] = v
	return nil
}
func demo() (any, error) {
	d := Display{}
	_ = d.Add("account-summary", "fictional balance")
	_ = d.Hide("account-summary", true)
	_ = d.Hide("account-summary", false)
	return d, nil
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
