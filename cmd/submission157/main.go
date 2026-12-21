package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Report struct {
	Words  int
	Issues []string
}

func inspect(body, abstract string) Report {
	n := len(strings.Fields(body)) + len(strings.Fields(abstract))
	v := Report{n, []string{}}
	if strings.TrimSpace(abstract) == "" {
		v.Issues = append(v.Issues, "abstract missing")
	}
	if n > 5000 {
		v.Issues = append(v.Issues, "word limit exceeded")
	}
	return v
}
func demo() (any, error) {
	return inspect("A fictional networking study with measured results.", "We compare bounded message queues."), nil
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
