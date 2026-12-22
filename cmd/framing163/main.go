package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
)

func encode(data []byte) ([]byte, error) {
	if len(data) == 0 || len(data) > 4096 {
		return nil, fmt.Errorf("invalid payload length")
	}
	out := make([]byte, len(data)+4)
	binary.BigEndian.PutUint16(out, uint16(len(data)))
	copy(out[2:], data)
	return out, nil
}
func decode(frame []byte) ([]byte, error) {
	if len(frame) < 4 {
		return nil, fmt.Errorf("short frame")
	}
	n := int(binary.BigEndian.Uint16(frame))
	if n < 1 || n > 4096 || len(frame) != n+4 || frame[n+2] != 0 || frame[n+3] != 0 {
		return nil, fmt.Errorf("invalid frame or terminator")
	}
	return append([]byte{}, frame[2:n+2]...), nil
}
func demo() (any, error) {
	f, e := encode([]byte("fictional-record"))
	if e != nil {
		return nil, e
	}
	v, e := decode(f)
	return string(v), e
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
