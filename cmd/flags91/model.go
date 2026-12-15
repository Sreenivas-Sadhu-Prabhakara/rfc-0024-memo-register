package main

import (
	"fmt"
	"html/template"
	"strings"
)

// Operation describes one of the sixteen four-bit USER-USER operations.
type Operation struct {
	Name       string
	Code       uint8
	Block      bool
	TakesCount bool
	CountBits  uint32
}

var operations = []Operation{
	{"NUL", 0, false, false, 0},
	{"RS", 1, false, false, 0},
	{"GS", 2, false, false, 0},
	{"FS", 3, false, false, 0},
	{"ESC", 4, false, false, 0},
	{"RESERVED", 5, false, false, 0},
	{"EOM", 6, false, true, 16},
	{"SIZE", 7, false, true, 8},
	{"IGNORE", 8, false, true, 8},
	{"SYS", 9, true, true, 8},
	{"CONTROL", 10, true, true, 8},
	{"STATUS", 11, true, true, 8},
	{"LABEL", 12, true, true, 8},
	{"KEY", 13, true, true, 8},
	{"ASCII", 14, true, true, 8},
	{"BLOCK", 15, true, true, 8},
}

func lookup(name string) (Operation, bool) {
	for _, o := range operations {
		if o.Name == name {
			return o, true
		}
	}
	return Operation{}, false
}

func operationNames() string {
	names := make([]string, len(operations))
	for i, o := range operations {
		names[i] = o.Name
	}
	return strings.Join(names, ", ")
}

type Flag struct {
	Operation string  `json:"operation"`
	Count     *uint32 `json:"count,omitempty"`
}
type Stream struct {
	Name  string `json:"name"`
	Flags []Flag `json:"flags"`
}
type Scenario struct {
	Streams []Stream `json:"streams"`
}

type Decoded struct {
	Index       int     `json:"index"`
	Operation   string  `json:"operation"`
	Code        uint8   `json:"operation_code"`
	Class       string  `json:"class"`
	Count       *uint32 `json:"count,omitempty"`
	ByteSize    *uint32 `json:"byte_size_in_effect,omitempty"`
	FlagBits    uint32  `json:"flag_bits"`
	DataBits    uint64  `json:"data_bits"`
	ThroughBits uint64  `json:"bits_through_flag"`
}
type Finding struct {
	Index     int    `json:"flag_index"`
	Operation string `json:"operation"`
	Kind      string `json:"kind"`
	Detail    string `json:"detail"`
}
type Result struct {
	Name        string    `json:"name"`
	Flags       []Decoded `json:"flags"`
	WhyteFlags  int       `json:"whyte_flags"`
	BlockFlags  int       `json:"block_flags"`
	DataBits    uint64    `json:"data_bits"`
	IgnoredBits uint64    `json:"ignored_bits"`
	TotalBits   uint64    `json:"total_bits"`
	StatedBits  *uint32   `json:"eom_stated_bits,omitempty"`
	Records     int       `json:"records_ended"`
	Groups      int       `json:"groups_ended"`
	Files       int       `json:"files_ended"`
	Escaped     bool      `json:"escaped"`
	Findings    []Finding `json:"findings"`
}
type Report struct {
	Streams []Result `json:"streams"`
}

func (r Result) Clean() bool { return len(r.Findings) == 0 }

// Operations exposes the flag table to the HTML template.
func (Report) Operations() []Operation { return operations }

func (o Operation) Class() string {
	if o.Block {
		return "block"
	}
	return "whyte"
}

func plan(s Scenario) (Report, error) {
	report := Report{Streams: []Result{}}
	if len(s.Streams) < 1 || len(s.Streams) > 20 {
		return report, fmt.Errorf("expected 1..20 streams, got %d", len(s.Streams))
	}
	for _, in := range s.Streams {
		if strings.TrimSpace(in.Name) == "" {
			return Report{}, fmt.Errorf("stream name must not be blank")
		}
		if len(in.Flags) > 500 {
			return Report{}, fmt.Errorf("stream %q carries %d flags, more than the 500 permitted", in.Name, len(in.Flags))
		}
		row := Result{Name: in.Name, Flags: []Decoded{}, Findings: []Finding{}}
		var size *uint32 // byte size set by the last preceding SIZE flag
		var bits uint64
		for i, f := range in.Flags {
			op, ok := lookup(f.Operation)
			if !ok {
				return Report{}, fmt.Errorf("stream %q flag %d: unknown operation %q; expected one of %s", in.Name, i, f.Operation, operationNames())
			}
			if op.TakesCount && f.Count == nil {
				return Report{}, fmt.Errorf("stream %q flag %d: %s requires a count", in.Name, i, op.Name)
			}
			if !op.TakesCount && f.Count != nil {
				return Report{}, fmt.Errorf("stream %q flag %d: %s takes no count", in.Name, i, op.Name)
			}
			if op.Name == "SIZE" && *f.Count > 255 {
				return Report{}, fmt.Errorf("stream %q flag %d: byte size %d is outside the permitted 0..255 bits", in.Name, i, *f.Count)
			}
			if op.TakesCount && uint64(*f.Count) >= uint64(1)<<op.CountBits {
				return Report{}, fmt.Errorf("stream %q flag %d: count %d does not fit the %d-bit %s count field", in.Name, i, *f.Count, op.CountBits, op.Name)
			}

			d := Decoded{Index: i, Operation: op.Name, Code: op.Code, Class: op.Class(), Count: f.Count, FlagBits: 4 + op.CountBits}
			if op.Block {
				row.BlockFlags++
			} else {
				row.WhyteFlags++
			}
			switch op.Name {
			case "RS":
				row.Records++
			case "GS":
				row.Groups++
			case "FS":
				row.Files++
			case "ESC":
				row.Escaped = true
			case "RESERVED":
				row.Findings = append(row.Findings, Finding{i, op.Name, "reserved_operation",
					"operation 5 is reserved for later assignment by RFC 91 and carries no defined meaning"})
			case "SIZE":
				v := *f.Count
				size = &v
			case "IGNORE":
				d.DataBits = uint64(*f.Count)
				row.IgnoredBits += d.DataBits
			}
			if op.Block {
				effective := size
				if op.Name == "ASCII" {
					eight := uint32(8)
					effective = &eight // byte size is implicit for ASCII
				} else if size == nil {
					row.Findings = append(row.Findings, Finding{i, op.Name, "missing_size",
						fmt.Sprintf("%s is a block flag and no SIZE flag precedes it in this message; RFC 91 calls that a definite error, and the block length cannot be determined", op.Name)})
				}
				if effective != nil {
					d.ByteSize = effective
					d.DataBits = uint64(*f.Count) * uint64(*effective)
					row.DataBits += d.DataBits
				}
			}
			bits += uint64(d.FlagBits) + d.DataBits
			d.ThroughBits = bits
			if op.Name == "EOM" {
				stated := *f.Count
				row.StatedBits = &stated
				if uint64(stated) != bits {
					row.Findings = append(row.Findings, Finding{i, op.Name, "eom_bit_count_mismatch",
						fmt.Sprintf("EOM states %d bits but the message recomputes to %d bits through the last bit of the EOM count field", stated, bits)})
				}
			}
			row.Flags = append(row.Flags, d)
		}
		row.TotalBits = bits
		if last := len(row.Flags) - 1; !row.Escaped && (last < 0 || row.Flags[last].Operation != "EOM") {
			name := ""
			if last >= 0 {
				name = row.Flags[last].Operation
			}
			row.Findings = append(row.Findings, Finding{last, name, "missing_eom",
				"RFC 91 requires EOM at the end of each message unless ESC has appeared; the index names the last flag, after which EOM should have followed"})
		}
		report.Streams = append(report.Streams, row)
	}
	return report, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 91 &middot; USER-USER flag stream decoder</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e6edf4;padding:0 .2rem}li{margin:.3rem 0}.bad{color:#8a1b1b}</style>
<h1>RFC 91 &middot; USER-USER flag stream decoder</h1>
<p>George Mealy's December 1970 proposal puts a small tag in front of every piece of data on a link, so the receiver always knows what is coming and how much of it. Each tag has the shape <code>OPERATION COUNT DATA</code>. The operation field is always present and is four bits, so there are exactly sixteen operations. The count field is eight bits wide, except inside EOM where it is sixteen. Tags that are followed by a data block are <em>block flags</em>; the rest are <em>whyte flags</em>, named after a secretary who could not spell "white".</p>
<p>A data byte here is not eight bits by default. The byte size is whatever the last preceding SIZE flag said, anywhere from zero to 255 bits, so a sender can use the word size natural to either host. That is why RFC 91 insists a SIZE flag appear in every message before any block flag, ASCII excepted: ASCII bytes are always eight bits. A message ends with EOM, whose count restates the total number of bits from the first bit after the marking through the last bit of the EOM count field, as a check on the hardware and on the "HOST mushyware". Only ESC, the deliberate escape hatch to local convention, excuses a missing EOM.</p>
<h2>The sixteen operations</h2>
<table><thead><tr><th>Code</th><th>Name</th><th>Class</th><th>Count</th><th>Meaning</th></tr></thead><tbody>
<tr><td>0</td><td>NUL</td><td>whyte</td><td>none</td><td>No operation; consider the next flag. A space filler.</td></tr>
<tr><td>1</td><td>RS</td><td>whyte</td><td>none</td><td>Record separator: end of a logical record.</td></tr>
<tr><td>2</td><td>GS</td><td>whyte</td><td>none</td><td>Group separator: end of a group of records.</td></tr>
<tr><td>3</td><td>FS</td><td>whyte</td><td>none</td><td>File separator: end of a file. The link may stay connected.</td></tr>
<tr><td>4</td><td>ESC</td><td>whyte</td><td>none</td><td>Escape to local convention for flags. Excuses a missing EOM.</td></tr>
<tr><td>5</td><td>RESERVED</td><td>whyte</td><td>none</td><td>Reserved for later assignment. Using it is rejected here.</td></tr>
<tr><td>6</td><td>EOM N</td><td>whyte</td><td>16 bits</td><td>End of message; N restates the message's total bit count.</td></tr>
<tr><td>7</td><td>SIZE N</td><td>whyte</td><td>8 bits</td><td>Byte size is N bits, 0 to 255, for the blocks that follow.</td></tr>
<tr><td>8</td><td>IGNORE N</td><td>whyte</td><td>8 bits</td><td>Ignore the following N data bits. A space filler.</td></tr>
<tr><td>9</td><td>SYS N</td><td>block</td><td>8 bits</td><td>N bytes of data for the receiving host system itself.</td></tr>
<tr><td>10</td><td>CONTROL N</td><td>block</td><td>8 bits</td><td>N bytes of control data: "try to do the following".</td></tr>
<tr><td>11</td><td>STATUS N</td><td>block</td><td>8 bits</td><td>N bytes of status data: "but I feel this way, doctor."</td></tr>
<tr><td>12</td><td>LABEL N</td><td>block</td><td>8 bits</td><td>N bytes identifying the data that follows, at file or group level.</td></tr>
<tr><td>13</td><td>KEY N</td><td>block</td><td>8 bits</td><td>N bytes of key or address data, at record or item level.</td></tr>
<tr><td>14</td><td>ASCII N</td><td>block</td><td>8 bits</td><td>N bytes of ASCII. Byte size is implicitly 8; EBCDIC is forbidden.</td></tr>
<tr><td>15</td><td>BLOCK N</td><td>block</td><td>8 bits</td><td>N bytes of plain data at the current SIZE.</td></tr>
</tbody></table>
<h2>Decoded streams</h2>
<p>Each stream below is one message. The decoder walks it in order, classifies every flag, tracks the byte size in force, accumulates the bit count RFC 91 prescribes, and reports each violation against the index of the flag that caused it.</p>
{{range .Streams}}<article><h2>{{.Name}}</h2>
<p>Flags: {{len .Flags}} ({{.WhyteFlags}} whyte, {{.BlockFlags}} block) &middot; Data bits carried: {{.DataBits}} &middot; Ignored bits: {{.IgnoredBits}} &middot; Recomputed total: {{.TotalBits}} bits &middot; EOM states: {{if .StatedBits}}{{.StatedBits}} bits{{else}}no EOM{{end}}</p>
<p>Structure implied by the separators: {{.Records}} record(s) ended, {{.Groups}} group(s) ended, {{.Files}} file(s) ended{{if .Escaped}} &middot; ESC appeared, so flag interpretation passes to local convention{{end}}</p>
{{if .Clean}}<p>No violations found.</p>{{else}}<p class="bad">Violations:</p><ul>{{range .Findings}}<li class="bad">Flag {{.Index}}{{if .Operation}} ({{.Operation}}){{end}} &mdash; {{.Kind}}: {{.Detail}}</li>{{end}}</ul>{{end}}
<table><thead><tr><th>Index</th><th>Operation</th><th>Code</th><th>Class</th><th>Count</th><th>Byte size in effect</th><th>Flag bits</th><th>Data bits</th><th>Bits through this flag</th></tr></thead><tbody>
{{range .Flags}}<tr><td>{{.Index}}</td><td>{{.Operation}}</td><td>{{.Code}}</td><td>{{.Class}}</td><td>{{if .Count}}{{.Count}}{{else}}&mdash;{{end}}</td><td>{{if .ByteSize}}{{.ByteSize}}{{else}}&mdash;{{end}}</td><td>{{.FlagBits}}</td><td>{{.DataBits}}</td><td>{{.ThroughBits}}</td></tr>{{end}}</tbody></table></article>{{end}}
<h2>What this model does and does not do</h2>
<p>The input is a structured list of flags, not a raw bit stream, so the four-bit operation field and the eight- or sixteen-bit count field are modelled by their widths rather than actually packed and parsed out of bits. The widths are what the bit total is computed from; no bit shifting happens. Data blocks are given by their byte counts only, since RFC 91 leaves the meaning of CONTROL, STATUS, LABEL, KEY and SYS payloads entirely to local agreement between the two user processes, and so does this lab.</p>
<p>When a block flag has no SIZE in force, its block length genuinely cannot be determined, so it adds no data bits to the recomputed total. That understated total is the symptom, and it is exactly why the RFC calls a missing SIZE a definite error. IGNORE's count is read as a number of bits to skip, which join the message total but are not counted as data carried.</p>
<p>There is no Network Control Program here, no marking bits and no padding: the protocol applies only to the bits between them, and that is all this decodes. A zero-bit byte size is accepted because the RFC explicitly allows it. This is an educational model of a proposal that was never standardised, not a historically compliant implementation.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc91.txt">Official RFC 91</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
