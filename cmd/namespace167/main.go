package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Key struct {
	Host   uint8
	Socket uint32
}
type Registry map[Key]string

func (r Registry) Claim(k Key, owner string) error {
	if r == nil || owner == "" {
		return fmt.Errorf("invalid registry or owner")
	}
	if _, ok := r[k]; ok {
		return fmt.Errorf("occupied")
	}
	r[k] = owner
	return nil
}
func (r Registry) Release(k Key, owner string) error {
	v, ok := r[k]
	if !ok || v != owner {
		return fmt.Errorf("owner mismatch")
	}
	delete(r, k)
	return nil
}
func demo() (any, error) {
	r := Registry{}
	_ = r.Claim(Key{1, 7}, "service-a")
	_ = r.Claim(Key{2, 7}, "service-b")
	return map[string]int{"allocations": len(r)}, nil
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
