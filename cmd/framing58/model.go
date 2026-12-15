package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"strings"
)

// RFC 58 reports an unsolved problem rather than proposing a protocol.
// Skinner records that the network meeting liked "the inclusion of some sort
// of a bit count or data type specification to precede the logical message",
// and then asks what happens once the relation between physical and logical
// messages is severed: the network becomes "a virtually infinite bit stream
// with no physical delineations". A header and a bit count per message work
// well enough "as long as there are no errors along the line", but if a bit is
// dropped there is no way to find the start of the next logical message other
// than brute force - shifting the stream bit by bit "and seeing if the data
// looked reasonable", which is slow and risks "false synchronism".
//
// This lab reads exactly that kind of stream: a byte count preceding each
// logical message, with no physical boundaries to fall back on. A reader that
// believes the count has no independent way to tell a good count from a
// corrupted one, so a damaged count is followed off the end of the message and
// the parse fails somewhere later, which is the cost RFC 58 is pointing at.

// maxFrame bounds one logical message. It is a modern safety limit on a
// reader that must allocate before it can verify, not an RFC 58 figure.
const maxFrame = 1024

// decode reads length-prefixed logical messages from an undelimited stream.
// Each message is preceded by a two-byte big-endian byte count. This is the
// preserved exercise: a modern byte-count prefix, not an RFC-defined format.
func decode(r io.Reader) ([][]byte, error) {
	out := [][]byte{}
	for {
		var h [2]byte
		n, e := io.ReadFull(r, h[:])
		if e == io.EOF && n == 0 {
			return out, nil
		}
		if e != nil {
			return nil, fmt.Errorf("truncated header: %w", e)
		}
		size := int(binary.BigEndian.Uint16(h[:]))
		if size > maxFrame {
			return nil, fmt.Errorf("frame exceeds %d bytes", maxFrame)
		}
		b := make([]byte, size)
		if _, e = io.ReadFull(r, b); e != nil {
			return nil, fmt.Errorf("truncated payload: %w", e)
		}
		out = append(out, b)
	}
}

// chunks delivers at most n bytes per Read, so a case can show that the
// decoder does not depend on physical read boundaries.
type chunks struct {
	b []byte
	n int
}

func (c *chunks) Read(p []byte) (int, error) {
	if len(c.b) == 0 {
		return 0, io.EOF
	}
	n := c.n
	if n > len(p) {
		n = len(p)
	}
	if n > len(c.b) {
		n = len(c.b)
	}
	copy(p, c.b[:n])
	c.b = c.b[n:]
	return n, nil
}

// Case is one named octet stream offered to the decoder.
type Case struct {
	Name string `json:"name"`
	// Stream is the raw stream as hex. Spaces are allowed so a committed
	// sample can separate each count from its payload.
	Stream string `json:"stream"`
	// Chunk is how many bytes each Read returns. Zero reads as much as the
	// decoder asks for.
	Chunk int `json:"chunk,omitempty"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

// Frame is one decoded logical message.
type Frame struct {
	Index  int    `json:"index"`
	Length int    `json:"length"`
	Hex    string `json:"hex"`
	Text   string `json:"text"`
}

type Result struct {
	Name   string  `json:"name"`
	Stream string  `json:"stream"`
	Bytes  int     `json:"bytes"`
	Chunk  int     `json:"chunk,omitempty"`
	Frames []Frame `json:"frames"`
	Error  string  `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// printable renders a payload for a human reader, with every byte outside
// printable ASCII shown as a dot.
func printable(b []byte) string {
	var sb strings.Builder
	for _, c := range b {
		if c >= 0x20 && c < 0x7f {
			sb.WriteByte(c)
		} else {
			sb.WriteByte('.')
		}
	}
	return sb.String()
}

// parse decodes one case's stream, returning the frames or the reason the
// stream could not be read to its end.
func parse(c Case) ([]Frame, int, error) {
	raw, err := hex.DecodeString(strings.ReplaceAll(c.Stream, " ", ""))
	if err != nil {
		return nil, 0, fmt.Errorf("stream is not an even number of hex digits")
	}
	if c.Chunk < 0 {
		return nil, len(raw), fmt.Errorf("negative chunk size")
	}
	var r io.Reader = bytes.NewReader(raw)
	if c.Chunk > 0 {
		r = &chunks{b: raw, n: c.Chunk}
	}
	decoded, err := decode(r)
	if err != nil {
		return nil, len(raw), err
	}
	frames := []Frame{}
	for i, f := range decoded {
		frames = append(frames, Frame{Index: i + 1, Length: len(f), Hex: hex.EncodeToString(f), Text: printable(f)})
	}
	return frames, len(raw), nil
}

func plan(s Scenario) (Report, error) {
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return Report{}, fmt.Errorf("provide between 1 and 20 cases, got %d", len(s.Cases))
	}
	r := Report{Results: []Result{}}
	names := map[string]bool{}
	for i, c := range s.Cases {
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 || names[c.Name] {
			return Report{}, fmt.Errorf("case %d has a blank, untrimmed, overlong or duplicate name", i+1)
		}
		names[c.Name] = true
		row := Result{Name: c.Name, Stream: c.Stream, Chunk: c.Chunk, Frames: []Frame{}}
		// A stream the decoder refuses is reported in place rather than
		// failing the run, so the sample input can show a rejection.
		frames, size, err := parse(c)
		row.Bytes = size
		if err != nil {
			row.Error = err.Error()
		} else {
			row.Frames = frames
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 58 &middot; Byte-count framing over an undelimited stream</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 58 &middot; Byte-count framing over an undelimited stream</h1>
<p>RFC 58, written by T. P. Skinner at MIT Project MAC in June 1970, raises a problem instead of settling it. The network meeting had discussed whether a logical message must begin on a physical message boundary, and the solution that &ldquo;seemed most pleasing&rdquo; was to put some sort of bit count or data type specification in front of each logical message. But if the relation between physical and logical messages is severed completely, Skinner points out, the network becomes &ldquo;a virtually infinite bit stream with no physical delineations&rdquo;. A header and a count work &ldquo;as long as there are no errors along the line&rdquo;; once a bit is dropped there is no way to find the start of the next logical message except brute force &mdash; shifting the stream along and &ldquo;seeing if the data looked reasonable&rdquo; &mdash; which is slow and can produce false synchronism.</p>
<p>This lab reads exactly that kind of stream. Each logical message is preceded by a two-byte big-endian byte count, and nothing else marks where a message starts or ends. The decoder believes the count, because it has nothing else to believe: it cannot tell a good count from a corrupted one, so a damaged count is followed past the end of its message and the failure surfaces somewhere later in the stream, or not at all. Each case below is one octet stream. The chunk column is how many bytes each read returned, which shows that the decoder does not depend on physical read boundaries &mdash; and therefore cannot use them to resynchronize either.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Stream: <code>{{.Stream}}</code> &middot; {{.Bytes}} byte(s) &middot; Read size: {{if .Chunk}}{{.Chunk}} byte(s) per read{{else}}whole stream{{end}} &middot; Logical messages decoded: {{len .Frames}}</p>
{{if .Error}}<p><strong>Rejected:</strong> {{.Error}}</p>{{end}}
{{if .Frames}}<table>
<thead><tr><th scope="col">Message</th><th scope="col">Declared byte count</th><th scope="col">Payload bytes</th><th scope="col">Payload as text</th></tr></thead>
<tbody>
{{range .Frames}}<tr><td>{{.Index}}</td><td>{{.Length}}</td><td><code>{{if .Hex}}{{.Hex}}{{else}}&mdash;{{end}}</code></td><td><code>{{if .Text}}{{.Text}}{{else}}&mdash;{{end}}</code></td></tr>
{{end}}</tbody>
</table>{{end}}
</article>
{{end}}
<p>A rejected stream yields no messages at all here, not a partial list: the decoder stops at the first count it cannot honour, and everything after that point is unreadable without the brute-force search RFC 58 describes. That is the cost the memo is pointing at, and this lab does not implement any recovery from it &mdash; no resynchronization, no error message back to the sending host, no flush-and-restart handshake, and no reinstated physical boundary to scan for a plausible header. Byte counts are an educational modern stand-in for the bit count RFC 58 discusses, with a 1024-byte ceiling per message that the memo does not specify. An educational reading of a 1970 problem statement, not standards compliance or a production framing recommendation.</p>
<p>Static saved Go output, not a live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc58.txt">Official RFC 58</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
