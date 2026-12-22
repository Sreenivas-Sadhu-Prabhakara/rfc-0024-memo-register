package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func resolve(prefix string) (string, error) {
	prefix = strings.ReplaceAll(prefix, " ", "")
	if prefix == "" {
		return "", fmt.Errorf("empty prefix")
	}
	commands := []string{"DEFFORM", "ENDFORM", "PURGE", "LISTNAMES", "LISTFORM", "DUPLEXCONNECT", "SIMPLEXCONNECT", "ABORT"}
	match := ""
	for _, c := range commands {
		if strings.HasPrefix(c, prefix) {
			if match != "" {
				return "", fmt.Errorf("ambiguous prefix")
			}
			match = c
		}
	}
	if match == "" {
		return "", fmt.Errorf("unknown command")
	}
	return match, nil
}
func demo() (any, error) { return resolve("LISTF") }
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
