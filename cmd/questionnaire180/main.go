package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Response struct {
	NetworkAccess                                      bool
	Reason, Naming, Access, Directories, Functions, IO string
}

func missing(v Response) []string {
	out := []string{}
	if !v.NetworkAccess {
		if strings.TrimSpace(v.Reason) == "" {
			out = append(out, "decline reason")
		}
		return out
	}
	for _, s := range []struct{ k, v string }{{"naming", v.Naming}, {"access controls", v.Access}, {"directories", v.Directories}, {"functions", v.Functions}, {"I/O modes", v.IO}} {
		if strings.TrimSpace(s.v) == "" {
			out = append(out, s.k)
		}
	}
	return out
}
func demo() (any, error) {
	return missing(Response{NetworkAccess: true, Naming: "host syntax documented"}), nil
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
