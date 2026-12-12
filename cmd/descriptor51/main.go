package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type Descriptor struct {
	Environment string `json:"environment"`
	Data        string `json:"data"`
	Control     string `json:"control"`
	Operations  string `json:"operations"`
}

func missing(d Descriptor) []string {
	out := []string{}
	for _, v := range []struct{ name, value string }{{"environment", d.Environment}, {"data", d.Data}, {"control", d.Control}, {"operations", d.Operations}} {
		if strings.TrimSpace(v.value) == "" {
			out = append(out, v.name)
		}
	}
	return out
}
func run(r io.Reader, w io.Writer) error {
	b, e := io.ReadAll(io.LimitReader(r, 65537))
	if e != nil {
		return e
	}
	if len(b) > 65536 {
		return fmt.Errorf("input exceeds 64 KiB")
	}
	var d Descriptor
	if e = json.Unmarshal(b, &d); e != nil {
		return e
	}
	return json.NewEncoder(w).Encode(struct {
		Missing []string `json:"missing_sections"`
	}{missing(d)})
}
func main() {
	if e := run(os.Stdin, os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
