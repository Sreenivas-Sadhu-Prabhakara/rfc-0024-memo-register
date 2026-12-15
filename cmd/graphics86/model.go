package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 86 proposes a network standard graphics data stream (NGDS). The stream
// is parsed into commands in prefix form: an eight bit operation code followed
// by any arguments. Only two commands are defined.
//
//	Erase   opcode 0, no arguments. Makes all lists null.
//	Replace opcode 1, a 16 bit list name, an 8 bit subargument count, then
//	        that many subarguments, rebuilding the named list.
//
// The five subargument types correspond to the five display item types, with
// <a>..<e> valued 0..4:
//
//	a <x> <y>          move beam, relative to current origin
//	b <x> <y>          draw vector to that point
//	c                  display current point
//	d <n> <c>...<c>    display n ASCII characters
//	e <g> <x> <y>      execute list g with origin <x,y> added to current origin
//
// x, y and g are 16 bit; n is an 8 bit count; c is an ASCII character code.
// This decoder reports the command and item structure of a stream. It does not
// draw anything and does not execute the display list.
const (
	opErase   = 0
	opReplace = 1

	itemMove   = 0
	itemVector = 1
	itemPoint  = 2
	itemChars  = 3
	itemCall   = 4

	// Screen positions are unsigned 16 bit fractions of the screen width and
	// height, measured from the left and bottom edges respectively.
	fractionScale = 65536.0
)

type Stream struct {
	Name string `json:"name"`
	// Hex is the NGDS octets as hex digits. A hex string keeps the sample
	// input readable; []byte would arrive as base64 and hide the structure.
	Hex string `json:"hex"`
}

// octets parses the hex field, ignoring spaces so a stream can be grouped by
// field in the sample file.
func octets(h string) ([]byte, error) {
	var out []byte
	hi := -1
	for i, c := range h {
		var v int
		switch {
		case c >= '0' && c <= '9':
			v = int(c - '0')
		case c >= 'a' && c <= 'f':
			v = int(c-'a') + 10
		case c >= 'A' && c <= 'F':
			v = int(c-'A') + 10
		case c == ' ' || c == '\n' || c == '\t':
			continue
		default:
			return nil, fmt.Errorf("character %q at position %d is not a hex digit", string(c), i)
		}
		if hi < 0 {
			hi = v
			continue
		}
		out = append(out, byte(hi<<4|v))
		hi = -1
	}
	if hi >= 0 {
		return nil, fmt.Errorf("hex stream has an odd number of digits")
	}
	return out, nil
}

type Scenario struct {
	Streams []Stream `json:"streams"`
}

// Item is one decoded subargument of a Replace command.
type Item struct {
	Kind string `json:"kind"`
	X    uint16 `json:"x,omitempty"`
	Y    uint16 `json:"y,omitempty"`
	// Fraction of screen width and height, as RFC 86 defines positions.
	XFraction float64 `json:"x_fraction,omitempty"`
	YFraction float64 `json:"y_fraction,omitempty"`
	List      uint16  `json:"list,omitempty"`  // type e: the list executed
	Count     uint8   `json:"count,omitempty"` // type d: character count
	Text      string  `json:"text,omitempty"`  // type d: the characters
}

// Command is one decoded NGDS command.
type Command struct {
	Op     string `json:"op"`
	List   uint16 `json:"list"`            // Replace only: the list rebuilt
	Chief  bool   `json:"chief,omitempty"` // list name zero is the chief list
	Items  []Item `json:"items"`
	Offset int    `json:"byte_offset"`
}

type Result struct {
	Name      string    `json:"name"`
	Bytes     int       `json:"bytes"`
	Commands  []Command `json:"commands"`
	Erases    int       `json:"erases"`
	Replaces  int       `json:"replaces"`
	Items     int       `json:"items"`
	Calls     int       `json:"calls"`      // type e items: subroutine calls
	Chars     int       `json:"characters"` // characters drawn by type d items
	Error     string    `json:"error,omitempty"`
	ErrorAt   int       `json:"error_at,omitempty"`
	Truncated bool      `json:"truncated"`
}
type Report struct {
	Results []Result `json:"results"`
}

// reader walks the stream, refusing to read past its end.
type reader struct {
	b []byte
	i int
}

func (r *reader) u8() (uint8, error) {
	if r.i+1 > len(r.b) {
		return 0, fmt.Errorf("stream ends mid-field at byte %d; 1 more byte needed", r.i)
	}
	v := r.b[r.i]
	r.i++
	return v, nil
}

func (r *reader) u16() (uint16, error) {
	if r.i+2 > len(r.b) {
		return 0, fmt.Errorf("stream ends mid-field at byte %d; 2 more bytes needed", r.i)
	}
	v := uint16(r.b[r.i])<<8 | uint16(r.b[r.i+1])
	r.i += 2
	return v, nil
}

// decodeItem reads one subargument.
func (r *reader) decodeItem() (Item, error) {
	kind, err := r.u8()
	if err != nil {
		return Item{}, err
	}
	switch kind {
	case itemMove, itemVector:
		x, err := r.u16()
		if err != nil {
			return Item{}, err
		}
		y, err := r.u16()
		if err != nil {
			return Item{}, err
		}
		name := "move"
		if kind == itemVector {
			name = "vector"
		}
		return Item{Kind: name, X: x, Y: y, XFraction: float64(x) / fractionScale, YFraction: float64(y) / fractionScale}, nil
	case itemPoint:
		return Item{Kind: "point"}, nil
	case itemChars:
		n, err := r.u8()
		if err != nil {
			return Item{}, err
		}
		var sb strings.Builder
		for k := 0; k < int(n); k++ {
			c, err := r.u8()
			if err != nil {
				return Item{}, err
			}
			// RFC 86: the set is ASCII excepting all form control characters,
			// but including space. Tab, return and line feed are to be
			// simulated by explicit beam positioning, so they are not text.
			if c < 0x20 || c > 0x7e {
				return Item{}, fmt.Errorf("character %d of a type d item is 0x%02x; RFC 86 excludes form control characters", k+1, c)
			}
			sb.WriteByte(c)
		}
		return Item{Kind: "characters", Count: n, Text: sb.String()}, nil
	case itemCall:
		g, err := r.u16()
		if err != nil {
			return Item{}, err
		}
		x, err := r.u16()
		if err != nil {
			return Item{}, err
		}
		y, err := r.u16()
		if err != nil {
			return Item{}, err
		}
		return Item{Kind: "execute", List: g, X: x, Y: y, XFraction: float64(x) / fractionScale, YFraction: float64(y) / fractionScale}, nil
	default:
		return Item{}, fmt.Errorf("subargument type %d is not one of the five RFC 86 item types", kind)
	}
}

func decode(s Stream, b []byte) Result {
	res := Result{Name: s.Name, Bytes: len(b), Commands: []Command{}}
	r := &reader{b: b}
	for r.i < len(r.b) {
		at := r.i
		op, err := r.u8()
		if err != nil {
			res.Error, res.ErrorAt, res.Truncated = err.Error(), at, true
			return res
		}
		switch op {
		case opErase:
			res.Commands = append(res.Commands, Command{Op: "erase", Items: []Item{}, Offset: at})
			res.Erases++
		case opReplace:
			name, err := r.u16()
			if err != nil {
				res.Error, res.ErrorAt, res.Truncated = err.Error(), at, true
				return res
			}
			count, err := r.u8()
			if err != nil {
				res.Error, res.ErrorAt, res.Truncated = err.Error(), at, true
				return res
			}
			cmd := Command{Op: "replace", List: name, Chief: name == 0, Items: []Item{}, Offset: at}
			for k := 0; k < int(count); k++ {
				item, err := r.decodeItem()
				if err != nil {
					res.Error, res.ErrorAt = fmt.Sprintf("subargument %d of the replace at byte %d: %v", k+1, at, err), at
					res.Truncated = strings.Contains(err.Error(), "stream ends")
					return res
				}
				switch item.Kind {
				case "execute":
					res.Calls++
				case "characters":
					res.Chars += int(item.Count)
				}
				cmd.Items = append(cmd.Items, item)
				res.Items++
			}
			res.Commands = append(res.Commands, cmd)
			res.Replaces++
		default:
			res.Error, res.ErrorAt = fmt.Sprintf("opcode %d at byte %d is not Erase (0) or Replace (1)", op, at), at
			return res
		}
	}
	return res
}

func plan(s Scenario) (Report, error) {
	if len(s.Streams) < 1 || len(s.Streams) > 20 {
		return Report{}, fmt.Errorf("provide between 1 and 20 streams, got %d", len(s.Streams))
	}
	r := Report{Results: []Result{}}
	for i, st := range s.Streams {
		if strings.TrimSpace(st.Name) == "" {
			return Report{}, fmt.Errorf("stream %d has no name", i+1)
		}
		b, err := octets(st.Hex)
		if err != nil {
			return Report{}, fmt.Errorf("stream %q: %w", st.Name, err)
		}
		if len(b) == 0 {
			return Report{}, fmt.Errorf("stream %q is empty; an NGDS stream is at least one opcode", st.Name)
		}
		r.Results = append(r.Results, decode(st, b))
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 86 &middot; Network graphics data stream decoder</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 86 &middot; Network graphics data stream decoder</h1>
<p>RFC 86 proposes a data stream of prefix commands: an eight bit opcode, then arguments. <code>Erase</code> (0) empties every list. <code>Replace</code> (1) carries a 16 bit list name, an 8 bit subargument count, and that many subarguments, rebuilding the named list. List name zero is the chief list, which the interpreter loops over. This decoder reports a stream's structure; it draws nothing.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>{{.Bytes}} bytes &middot; Erase: {{.Erases}} &middot; Replace: {{.Replaces}} &middot; Items: {{.Items}} &middot; Subroutine calls: {{.Calls}} &middot; Characters: {{.Chars}}</p>
{{if .Error}}<p><strong>Rejected at byte {{.ErrorAt}}:</strong> {{.Error}}</p>{{end}}
{{if .Commands}}<table>
<thead><tr><th scope="col">Byte</th><th scope="col">Command</th><th scope="col">List</th><th scope="col">Items</th></tr></thead>
<tbody>
{{range .Commands}}<tr><td>{{.Offset}}</td><td>{{.Op}}</td><td>{{if eq .Op "replace"}}{{.List}}{{if .Chief}} (chief){{end}}{{else}}&mdash;{{end}}</td><td>{{range .Items}}{{.Kind}}{{if eq .Kind "characters"}} &ldquo;{{.Text}}&rdquo;{{end}}{{if eq .Kind "execute"}} list {{.List}}{{end}}<br>{{else}}&mdash;{{end}}</td></tr>
{{end}}</tbody>
</table>{{end}}
</article>
{{end}}
<p><a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
