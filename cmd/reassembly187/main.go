package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Block struct {
	ID          string
	Sequence    int
	First, Last bool
	Data        string
}

func assemble(bs []Block) (string, error) {
	if len(bs) == 0 || len(bs) > 128 {
		return "", fmt.Errorf("invalid block count")
	}
	out := append([]Block{}, bs...)
	sort.Slice(out, func(i, j int) bool { return out[i].Sequence < out[j].Sequence })
	id := out[0].ID
	if id == "" {
		return "", fmt.Errorf("empty ID")
	}
	total := 0
	for i, b := range out {
		if b.ID != id || b.Sequence < 0 || b.Sequence > 1000000 || i > 0 && b.Sequence != out[i-1].Sequence+1 || b.First != (i == 0) || b.Last != (i == len(out)-1) {
			return "", fmt.Errorf("invalid sequence or flags")
		}
		total += len(b.Data)
		if total > 65536 {
			return "", fmt.Errorf("too large")
		}
	}
	var s strings.Builder
	for _, b := range out {
		s.WriteString(b.Data)
	}
	return s.String(), nil
}
func demo() (any, error) {
	return assemble([]Block{{"job-1", 11, false, true, "report"}, {"job-1", 10, true, false, "fictional-"}})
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
