# RFC 112: User/Server Site Protocol: Network Host Questionnaire

T.C. O'Sullivan of Raytheon Data Systems circulated this note on 1 April 1971, under NIC 5816, as the promised summary of the replies to RFC 106's questionnaire. Three weeks earlier RFC 106 had posted a blank ten-question form to the Technical Liaison at every HOST on the ARPA Network, asking how that system handled keyboard terminals; committee members then telephoned the sites to take the answers down. O'Sullivan drew the replies into a single hand-ruled chart, headed "ARPA Network User Terminal Support (Ref RFC 106, NIC note 5776)" and dated 25 March 1971, and sent it to the User/Server Site Protocol Committee, which was at that moment deciding what TELNET should be. His covering letter says the summary "points out some of the key differences between line-at-a-time and character-at-a-time (or both) in handling terminal support, especially with respect to control characters", and asks any site he had misread to write to him in Norwood, Massachusetts so he could correct the chart.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc112.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc112.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy, author **T.C. O'Sullivan**; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

**The substance is in the PDF rendition only.** The plain-text RFC carries the covering letter and then the line "[chart: ARPA Network User Terminal Support. Please view the PDF version of this RFC.]". The chart itself is two scanned pages of handwriting: page 2 holds CMU, CASE, HARVARD, SRAI, UTAH, BBN, ARC, MAC, SUAI and UCLA; page 3, printed sideways, holds UCSB, SDC, RAND, LL, MAC/Multics and RADC, with five numbered footnotes beneath them.

## Applications and exercise

A device or platform capability matrix, where the useful answer is not "what does each row support" but "which rows cannot work together"; a character-encoding or locale compatibility analysis across a fleet of services, finding the boundaries where a conversion has to be inserted; an integration readiness review that has to separate "this system answered no" from "nobody filled this cell in".

Selected: an interoperability fault-line analyser over the real transcribed matrix. It takes the sixteen site rows and reports which pairs of sites need code conversion to interoperate, which pairs disagree about line-at-a-time versus character-at-a-time input, which end-of-line conventions are in play, what the terminal buffers hold, how echo mode, error detection and paper tape support are distributed, and exactly which cells the chart never filled in.

The ten numbered columns of the chart are: 1 line or char, 2 terminal I/O buffer (IN and OUT), 3 end of line (CR / LF / NL / CR,LF), 4 special interrupt actions, 5 terminals supported, 6 internal representation, 7 communication modes, 8 initial echo mode, 9 error detection, 10 punched paper tape. Columns 1, 2, 3, 6, 8, 9 and 10 are modelled as structured values and drive the findings; columns 4, 5 and 7 are carried as transcribed prose and shown in the matrix.

**This repository already holds `cmd/survey106`, the tabulator for the questionnaire that produced this chart.** Because RFC 106 carries only the blank form and no site's replies, every answer in that lab was invented to exercise the bookkeeping. RFC 112 is the real reply data, so this lab transcribes rather than invents, and does not repeat survey106's completeness validation. Read survey106 as the question and this lab as the answer.

## Boundaries and tradeoffs

**The data was read by eye from a hand-drawn 1971 chart and may contain reading errors.** Nothing here was machine-extracted: the OCR transcript shipped with the scan mangles the table, so every value was read from the two page images. Where the chart repeats a value with a ditto mark, the mark was expanded to the value it repeats; a ditto is data, not a gap.

Sixteen site rows were transcribed. The seven structured columns give eight values per site, because the buffer column is counted once for each direction; that is 128 values in all, of which **13 are unknown**:

| Cell | Why it is unknown |
|---|---|
| SRAI buffer IN | illegible; reads approximately "23 u.ls" |
| SRAI buffer OUT | illegible; reads approximately "23 .." |
| ARC buffer OUT | illegible; reads "std" rather than a number |
| MAC (PDP-10 DMCG) buffer OUT | illegible; reads "std" rather than a number |
| SDC buffer OUT | legible, but the chart says "indeterminate", not a number |
| UCLA initial echo mode | a circled ditto mark with a question mark beside it |
| UCSB, SDC, RAND, LL, MAC (Multics), RADC initial echo mode | the chart writes "N.A." in all six cells |
| LL punched paper tape | the chart writes "N/A" |

Two further cells are blank or unreadable outside the structured set: UCLA's communication modes (column 7) is empty, and the circled footnote marker in RAND's CR cell points to a note whose text is not legible in the scan. The numbered footnotes that are legible explain that PDP-10s count as both character- and line-at-a-time because the hardware interrupts per character while the controlling process decides whether to act (footnote 1), that on the DEC 10/50 LF and several other terminators flush a buffered line to the user process (footnote 2), that paper tape support exists on the PDP-10 but is usually unused and is throttled exactly like keyboard input when the buffer fills (footnote 3), that Control B flips a PDP-10 user into the other handling mode (footnote 4), and that TENEX supports all communication modes in software (footnote 5).

**A blank cell is missing data, not a "no".** Unknown values are never defaulted: a site with no stated internal representation raises no conversion pair, a site with no stated end-of-line convention is excluded from the convention set, and a dynamic or pooled buffer is reported as "dynamic" and kept out of the minimum and maximum, because it reported no number to compare.

**The chart is a snapshot of 25 March 1971**, taken while TELNET was still under discussion and before several of these systems changed. O'Sullivan himself expected corrections. Nothing here describes any system in use today.

Mine, not the document's: the vocabulary `line` / `char` / `both` / blank, `ascii` / `ebcdic` / blank and `cr` / `lf` / `nl` / `crlf` / blank; the decision to reduce column 3, which the chart answers separately for CR, LF, NL and CR,LF, to the single convention that actually delivers the line to the process at that site; the 65535-character bound on a buffer size and the limit of 50 sites; the `dynamic` flag covering the chart's "dynamic buffer", "unlimited", "large shared buffer pool" and "terminal dependent"; and the names **MAC (PDP-10 DMCG)** and **MAC (Multics)**, because the chart writes "MAC" twice, for two different machines, and the tool rejects duplicate site names. UCLA's column 6 reads "EBCDIC [with ASCII option]" and is recorded as `ebcdic`, with the option kept in the row's note. No value was invented to fill a gap.

The tool compares cells; it does not know whether a site's answer was correct, or whether O'Sullivan transcribed the telephone call correctly. A pair listed as needing code conversion is a statement about two table cells, not a verified interoperability failure.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/matrix112 < cmd/matrix112/scenario.json
go test -race ./cmd/matrix112
go vet ./cmd/matrix112
go build ./cmd/matrix112
```

The hosted report is regenerated with `go run ./cmd/matrix112 -html < cmd/matrix112/scenario.json > docs/rfc112/index.html`.

Actual executed Go output:

```json
{
  "chart": "ARPA Network User Terminal Support (Ref RFC 106, NIC note 5776), dated 3-25-71, T. O'Sullivan [RDS]. Transcribed by eye from the PDF rendition of RFC 112, pages 2 and 3.",
  "sites": [
    {
      "site": "CMU",
      "system": "PDP-10 10/50",
      "line_or_char": "both",
      "buffer_in": {
        "chars": 80
      },
      "buffer_out": {
        "chars": 80
      },
      "end_of_line": "cr",
      "internal_representation": "ascii",
      "initial_echo_mode": "assumes terminal wants echo",
      "error_detection": false,
      "punched_paper_tape": true,
      "special_interrupt_actions": "Control C interrupts running program; 2nd Control C sends user to EXEC. If user program not running, 1st Control C returns to EXEC.",
      "terminals_supported": "TTY 33, 35 (ASCII); DATEL (EBCD)",
      "communication_modes": "Full duplex with/without echo; half duplex with answerback",
      "note": "Chart reflects CR+LF and sends the line to the process; NL marked N/A; CR,LF treated like CR+LF. Footnotes 1-4 attach to this row."
    },
    {
      "site": "CASE",
      "line_or_char": "both",
      "buffer_in": {
        "chars": 72
      },
      "buffer_out": {
        "chars": 72
      },
      "end_of_line": "cr",
      "internal_representation": "ascii",
      "initial_echo_mode": "assumes terminal wants echo",
      "error_detection": false,
      "punched_paper_tape": true,
      "special_interrupt_actions": "Same as CMU (ditto in the chart)",
      "terminals_supported": "TTY (ASCII); VT02 [DEC] (ASCII)",
      "communication_modes": "Full duplex with/without echo",
      "note": "Columns 3, 4, 8, 9 and 10 are ditto marks under CMU and are expanded here."
    },
    {
      "site": "HARVARD",
      "line_or_char": "both",
      "buffer_in": {
        "chars": 80
      },
      "buffer_out": {
        "chars": 80
      },
      "end_of_line": "cr",
      "internal_representation": "ascii",
      "initial_echo_mode": "assumes terminal wants echo",
      "error_detection": false,
      "punched_paper_tape": true,
      "special_interrupt_actions": "Same as CMU (ditto in the chart)",
      "terminals_supported": "TTY (ASCII); ARDS (ASCII)",
      "communication_modes": "Full duplex with/without echo",
      "note": "Ditto marks expanded."
    },
    {
      "site": "SRAI",
      "line_or_char": "both",
      "buffer_in": {
        "note": "illegible; reads approximately '23 u.ls'"
      },
      "buffer_out": {
        "note": "illegible; reads approximately '23 ..'"
      },
      "end_of_line": "cr",
      "internal_representation": "ascii",
      "initial_echo_mode": "assumes terminal wants echo",
      "error_detection": false,
      "punched_paper_tape": true,
      "special_interrupt_actions": "Same as CMU (ditto in the chart)",
      "terminals_supported": "TTY (ASCII); Delta Data [reading uncertain] (ASCII)",
      "communication_modes": "Full duplex with/without echo",
      "note": "SRI-AI. Both buffer figures are illegible in the scan and are left unknown."
    },
    {
      "site": "UTAH",
      "system": "PDP-10/E",
      "line_or_char": "both",
      "buffer_in": {
        "dynamic": true,
        "note": "dynamic buffer"
      },
      "buffer_out": {
        "dynamic": true,
        "note": "dynamic buffer"
      },
      "end_of_line": "cr",
      "internal_representation": "ascii",
      "initial_echo_mode": "assumes terminal wants echo",
      "error_detection": false,
      "punched_paper_tape": false,
      "special_interrupt_actions": "Same as CMU (ditto in the chart)",
      "terminals_supported": "TTY 33, 35 (ASCII)",
      "communication_modes": "Full duplex with/without echo",
      "note": "Chart adds 'Recall/Clear' under LF and 'like CR+LF' under CR,LF. Footnote 1: UTAH has somewhat modified the operation, using a PDP-8 front end."
    },
    {
      "site": "BBN",
      "system": "PDP-10 TENEX",
      "line_or_char": "both",
      "buffer_in": {
        "chars": 64
      },
      "buffer_out": {
        "chars": 64
      },
      "end_of_line": "cr",
      "internal_representation": "ascii",
      "initial_echo_mode": "assumes terminal wants echo",
      "error_detection": false,
      "punched_paper_tape": true,
      "special_interrupt_actions": "All control characters plus rubout, altmode etc. Control C same as CMU. Chart notes 'no special action' under LF.",
      "terminals_supported": "TTY 33, 35, 37 (ASCII)",
      "communication_modes": "All (footnote 5: TENEX provides strong software control support for all modes)",
      "note": "Ditto marks in columns 8 and 9 expanded."
    },
    {
      "site": "ARC",
      "line_or_char": "both",
      "buffer_in": {
        "chars": 80
      },
      "buffer_out": {
        "note": "illegible; reads 'std'"
      },
      "end_of_line": "cr",
      "internal_representation": "ascii",
      "initial_echo_mode": "assumes terminal wants echo",
      "error_detection": false,
      "punched_paper_tape": true,
      "special_interrupt_actions": "Same as CMU (ditto in the chart)",
      "terminals_supported": "TTY 33, 35, 37 (ASCII); T.I. Execuport (ASCII); Terminet (ASCII)",
      "communication_modes": "Full duplex with/without echo",
      "note": "SRI-ARC. The output buffer cell is not a legible number and is left unknown."
    },
    {
      "site": "MAC (PDP-10 DMCG)",
      "system": "PDP-10 DMCG",
      "line_or_char": "both",
      "buffer_in": {
        "chars": 80
      },
      "buffer_out": {
        "note": "illegible; reads 'std'"
      },
      "end_of_line": "cr",
      "internal_representation": "ascii",
      "initial_echo_mode": "assumes terminal wants echo",
      "error_detection": false,
      "punched_paper_tape": true,
      "special_interrupt_actions": "Control Z takes user up one level in job tree. Other interrupts application dependent.",
      "terminals_supported": "TTY 33, 35, 37 (ASCII); IMLAC (ASCII); ARDS (ASCII)",
      "communication_modes": "Full duplex with/without echo",
      "note": "The chart writes 'MAC' for this row and again for Multics; the name is qualified here to keep the two rows distinct."
    },
    {
      "site": "SUAI",
      "system": "PDP-10/6",
      "line_or_char": "both",
      "buffer_in": {
        "chars": 150
      },
      "buffer_out": {
        "chars": 150
      },
      "end_of_line": "cr",
      "internal_representation": "ascii",
      "initial_echo_mode": "assumes terminal wants echo",
      "error_detection": false,
      "punched_paper_tape": true,
      "special_interrupt_actions": "Same as CMU",
      "terminals_supported": "TTY 33, 35, 37 (ASCII); IMLAC (ASCII); ARDS (ASCII)",
      "communication_modes": "Full duplex with/without echo",
      "note": "Stanford AI Laboratory."
    },
    {
      "site": "UCLA",
      "system": "Sigma 7",
      "line_or_char": "both",
      "buffer_in": {
        "chars": 127
      },
      "buffer_out": {
        "chars": 1280
      },
      "end_of_line": "cr",
      "internal_representation": "ebcdic",
      "error_detection": false,
      "punched_paper_tape": false,
      "special_interrupt_actions": "Break: pass control to upper level process",
      "terminals_supported": "Data Disc display (ASCII); TTY 33, 35, 37 (ASCII); IMLAC (ASCII); Dataport 3300 (ASCII)",
      "note": "Column 6 reads 'EBCDIC [with ASCII option]'. Column 3 marks LF and NL 'equivalent to CR'. Column 7 is blank. Column 8 holds a circled ditto mark with a question mark and is left unknown."
    },
    {
      "site": "UCSB",
      "system": "360/75",
      "line_or_char": "char",
      "buffer_in": {
        "dynamic": true,
        "note": "unlimited"
      },
      "buffer_out": {
        "dynamic": true,
        "note": "unlimited"
      },
      "end_of_line": "nl",
      "internal_representation": "ebcdic",
      "error_detection": false,
      "punched_paper_tape": false,
      "special_interrupt_actions": ":RESET:",
      "terminals_supported": "Culler-Fried",
      "communication_modes": "Full duplex, no echo",
      "note": "CR, LF and CR,LF are all marked N/A; only NL acts, and it 'goes to new line'. Initial echo mode is marked N.A."
    },
    {
      "site": "SDC",
      "system": "360/65",
      "line_or_char": "line",
      "buffer_in": {
        "chars": 104
      },
      "buffer_out": {
        "note": "chart says 'indeterminate'"
      },
      "end_of_line": "cr",
      "internal_representation": "ebcdic",
      "error_detection": false,
      "punched_paper_tape": false,
      "special_interrupt_actions": "Break: stop output or cancel partial input. Echo CR.",
      "terminals_supported": "TTY (ASCII); Execuport (ASCII)",
      "communication_modes": "Half duplex with break",
      "note": "CR echoes LF and sends the line to the system; LF is 'like any other'; NL is N/A; CR,LF is 'like CR,LF'. Initial echo mode is marked N.A."
    },
    {
      "site": "RAND",
      "system": "360/65, 1800",
      "line_or_char": "both",
      "buffer_in": {
        "dynamic": true,
        "note": "large shared buffer pool"
      },
      "buffer_out": {
        "dynamic": true,
        "note": "large shared buffer pool"
      },
      "end_of_line": "cr",
      "internal_representation": "ebcdic",
      "error_detection": false,
      "punched_paper_tape": false,
      "special_interrupt_actions": "CR: wake up system if line starts with '/', otherwise send line to program. Band terminal has Return, Control and 44 special functions in addition to a pen interrupt key.",
      "terminals_supported": "Videographics",
      "communication_modes": "Full duplex with echo determined by character; keyboard edit mode",
      "note": "The CR cell carries a circled footnote marker whose text is not legible in the scan. Initial echo mode is marked N.A."
    },
    {
      "site": "LL",
      "system": "360/67 CP-CMS",
      "line_or_char": "line",
      "buffer_in": {
        "chars": 130
      },
      "buffer_out": {
        "chars": 130
      },
      "end_of_line": "nl",
      "internal_representation": "ebcdic",
      "error_detection": false,
      "special_interrupt_actions": "ATTN: awake process, i.e. stop output and give control to keyboard. INR and INT look like ATTN but are in the character stream.",
      "terminals_supported": "2741 (EBCD)",
      "communication_modes": "Half duplex, break and reverse break",
      "note": "Lincoln Laboratory. CR, LF and CR,LF are N/A; NL returns and line feeds, locks the keyboard and passes the line to the process. Initial echo mode is N.A. and punched paper tape is N/A, so both are unknown."
    },
    {
      "site": "MAC (Multics)",
      "system": "Multics",
      "line_or_char": "line",
      "buffer_in": {
        "dynamic": true,
        "note": "large shared buffer pool"
      },
      "buffer_out": {
        "dynamic": true,
        "note": "large shared buffer pool"
      },
      "end_of_line": "nl",
      "internal_representation": "ascii",
      "error_detection": false,
      "punched_paper_tape": false,
      "special_interrupt_actions": "Break or Attention takes the user to supervisory level after interrupting the running process.",
      "terminals_supported": "2741/1050 (EBCD); DATEL (EBCD); TTY 37 (ASCII)",
      "communication_modes": "Half duplex with break and attention",
      "note": "Column 6 reads 'ASCII, 7 bits in a 9 bit field'. CR gives no action on a TTY 37 and is N/A on a 2741; NL interrupts and sends the buffered line to the process. Initial echo mode is marked N.A."
    },
    {
      "site": "RADC",
      "system": "GE 635 / GECOS 3",
      "line_or_char": "line",
      "buffer_in": {
        "dynamic": true,
        "note": "terminal dependent: 80 or 1196"
      },
      "buffer_out": {
        "dynamic": true,
        "note": "terminal dependent: 80 or 1196"
      },
      "end_of_line": "cr",
      "internal_representation": "ascii",
      "error_detection": true,
      "punched_paper_tape": true,
      "special_interrupt_actions": "Break: same as Multics. Control A: detach from timesharing. Control C: attach to remote batch.",
      "terminals_supported": "TTY 33, 35, 37 (modified ASCII); Datanet 760 (ASCII); IBM 2741 (EBCD); IBM 1050 (EBCD)",
      "communication_modes": "Full duplex, no echo; half duplex, break and reverse break",
      "note": "Column 6 reads '7 bit ASCII in a 9 bit field'. Column 9 reads 'yes (even parity)'. CR returns LF and the line is interpreted; NL is stripped and treated as CR,LF; CR,LF is treated as CR. Initial echo mode is marked N.A."
    }
  ],
  "ascii_sites": [
    "CMU",
    "CASE",
    "HARVARD",
    "SRAI",
    "UTAH",
    "BBN",
    "ARC",
    "MAC (PDP-10 DMCG)",
    "SUAI",
    "MAC (Multics)",
    "RADC"
  ],
  "ebcdic_sites": [
    "UCLA",
    "UCSB",
    "SDC",
    "RAND",
    "LL"
  ],
  "internal_representation_unknown": [],
  "conversion_required_pairs": [
    "CMU \u003c-\u003e UCLA",
    "CMU \u003c-\u003e UCSB",
    "CMU \u003c-\u003e SDC",
    "CMU \u003c-\u003e RAND",
    "CMU \u003c-\u003e LL",
    "CASE \u003c-\u003e UCLA",
    "CASE \u003c-\u003e UCSB",
    "CASE \u003c-\u003e SDC",
    "CASE \u003c-\u003e RAND",
    "CASE \u003c-\u003e LL",
    "HARVARD \u003c-\u003e UCLA",
    "HARVARD \u003c-\u003e UCSB",
    "HARVARD \u003c-\u003e SDC",
    "HARVARD \u003c-\u003e RAND",
    "HARVARD \u003c-\u003e LL",
    "SRAI \u003c-\u003e UCLA",
    "SRAI \u003c-\u003e UCSB",
    "SRAI \u003c-\u003e SDC",
    "SRAI \u003c-\u003e RAND",
    "SRAI \u003c-\u003e LL",
    "UTAH \u003c-\u003e UCLA",
    "UTAH \u003c-\u003e UCSB",
    "UTAH \u003c-\u003e SDC",
    "UTAH \u003c-\u003e RAND",
    "UTAH \u003c-\u003e LL",
    "BBN \u003c-\u003e UCLA",
    "BBN \u003c-\u003e UCSB",
    "BBN \u003c-\u003e SDC",
    "BBN \u003c-\u003e RAND",
    "BBN \u003c-\u003e LL",
    "ARC \u003c-\u003e UCLA",
    "ARC \u003c-\u003e UCSB",
    "ARC \u003c-\u003e SDC",
    "ARC \u003c-\u003e RAND",
    "ARC \u003c-\u003e LL",
    "MAC (PDP-10 DMCG) \u003c-\u003e UCLA",
    "MAC (PDP-10 DMCG) \u003c-\u003e UCSB",
    "MAC (PDP-10 DMCG) \u003c-\u003e SDC",
    "MAC (PDP-10 DMCG) \u003c-\u003e RAND",
    "MAC (PDP-10 DMCG) \u003c-\u003e LL",
    "SUAI \u003c-\u003e UCLA",
    "SUAI \u003c-\u003e UCSB",
    "SUAI \u003c-\u003e SDC",
    "SUAI \u003c-\u003e RAND",
    "SUAI \u003c-\u003e LL",
    "UCLA \u003c-\u003e MAC (Multics)",
    "UCLA \u003c-\u003e RADC",
    "UCSB \u003c-\u003e MAC (Multics)",
    "UCSB \u003c-\u003e RADC",
    "SDC \u003c-\u003e MAC (Multics)",
    "SDC \u003c-\u003e RADC",
    "RAND \u003c-\u003e MAC (Multics)",
    "RAND \u003c-\u003e RADC",
    "LL \u003c-\u003e MAC (Multics)",
    "LL \u003c-\u003e RADC"
  ],
  "line_at_a_time_sites": [
    "SDC",
    "LL",
    "MAC (Multics)",
    "RADC"
  ],
  "character_at_a_time_sites": [
    "UCSB"
  ],
  "both_line_and_character_sites": [
    "CMU",
    "CASE",
    "HARVARD",
    "SRAI",
    "UTAH",
    "BBN",
    "ARC",
    "MAC (PDP-10 DMCG)",
    "SUAI",
    "UCLA",
    "RAND"
  ],
  "line_or_char_unknown": [],
  "line_versus_character_pairs": [
    "UCSB \u003c-\u003e SDC",
    "UCSB \u003c-\u003e LL",
    "UCSB \u003c-\u003e MAC (Multics)",
    "UCSB \u003c-\u003e RADC"
  ],
  "end_of_line_conventions": [
    {
      "value": "cr",
      "count": 13,
      "sites": [
        "CMU",
        "CASE",
        "HARVARD",
        "SRAI",
        "UTAH",
        "BBN",
        "ARC",
        "MAC (PDP-10 DMCG)",
        "SUAI",
        "UCLA",
        "SDC",
        "RAND",
        "RADC"
      ]
    },
    {
      "value": "nl",
      "count": 3,
      "sites": [
        "UCSB",
        "LL",
        "MAC (Multics)"
      ]
    }
  ],
  "distinct_end_of_line_conventions": [
    "cr",
    "nl"
  ],
  "end_of_line_unknown": [],
  "buffer_in": {
    "direction": "input",
    "minimum": {
      "chars": 64,
      "site": "BBN"
    },
    "maximum": {
      "chars": 150,
      "site": "SUAI"
    },
    "dynamic_sites": [
      "UTAH",
      "UCSB",
      "RAND",
      "MAC (Multics)",
      "RADC"
    ],
    "unknown_sites": [
      "SRAI"
    ]
  },
  "buffer_out": {
    "direction": "output",
    "minimum": {
      "chars": 64,
      "site": "BBN"
    },
    "maximum": {
      "chars": 1280,
      "site": "UCLA"
    },
    "dynamic_sites": [
      "UTAH",
      "UCSB",
      "RAND",
      "MAC (Multics)",
      "RADC"
    ],
    "unknown_sites": [
      "SRAI",
      "ARC",
      "MAC (PDP-10 DMCG)",
      "SDC"
    ]
  },
  "initial_echo_modes": [
    {
      "value": "assumes terminal wants echo",
      "count": 9,
      "sites": [
        "CMU",
        "CASE",
        "HARVARD",
        "SRAI",
        "UTAH",
        "BBN",
        "ARC",
        "MAC (PDP-10 DMCG)",
        "SUAI"
      ]
    }
  ],
  "initial_echo_unknown": [
    "UCLA",
    "UCSB",
    "SDC",
    "RAND",
    "LL",
    "MAC (Multics)",
    "RADC"
  ],
  "error_detection_sites": [
    "RADC"
  ],
  "no_error_detection_sites": [
    "CMU",
    "CASE",
    "HARVARD",
    "SRAI",
    "UTAH",
    "BBN",
    "ARC",
    "MAC (PDP-10 DMCG)",
    "SUAI",
    "UCLA",
    "UCSB",
    "SDC",
    "RAND",
    "LL",
    "MAC (Multics)"
  ],
  "error_detection_unknown": [],
  "punched_paper_tape_sites": [
    "CMU",
    "CASE",
    "HARVARD",
    "SRAI",
    "BBN",
    "ARC",
    "MAC (PDP-10 DMCG)",
    "SUAI",
    "RADC"
  ],
  "no_punched_paper_tape_sites": [
    "UTAH",
    "UCLA",
    "UCSB",
    "SDC",
    "RAND",
    "MAC (Multics)"
  ],
  "punched_paper_tape_unknown": [
    "LL"
  ],
  "coverage_gaps": [
    {
      "site": "SRAI",
      "column": "2 terminal I/O buffer (IN)"
    },
    {
      "site": "SRAI",
      "column": "2 terminal I/O buffer (OUT)"
    },
    {
      "site": "ARC",
      "column": "2 terminal I/O buffer (OUT)"
    },
    {
      "site": "MAC (PDP-10 DMCG)",
      "column": "2 terminal I/O buffer (OUT)"
    },
    {
      "site": "UCLA",
      "column": "8 initial echo mode"
    },
    {
      "site": "UCSB",
      "column": "8 initial echo mode"
    },
    {
      "site": "SDC",
      "column": "2 terminal I/O buffer (OUT)"
    },
    {
      "site": "SDC",
      "column": "8 initial echo mode"
    },
    {
      "site": "RAND",
      "column": "8 initial echo mode"
    },
    {
      "site": "LL",
      "column": "8 initial echo mode"
    },
    {
      "site": "LL",
      "column": "10 punched paper tape"
    },
    {
      "site": "MAC (Multics)",
      "column": "8 initial echo mode"
    },
    {
      "site": "RADC",
      "column": "8 initial echo mode"
    }
  ]
}
```

## What the chart says

| Finding | Result |
|---|---|
| Internal representation | 11 ASCII, 5 EBCDIC (UCLA, UCSB, SDC, RAND, LL), 0 unstated |
| Pairs needing code conversion | **55** of the 120 possible pairs |
| Input discipline | 11 both, 4 line at a time (SDC, LL, MAC/Multics, RADC), 1 character at a time (UCSB) |
| Pairs disagreeing outright | 4, all of them UCSB against a line-at-a-time site |
| End of line | CR at 13 sites, NL at 3 (UCSB, LL, MAC/Multics); 2 distinct conventions |
| Input buffer | 64 characters (BBN) to 150 (SUAI); 5 dynamic; 1 unknown |
| Output buffer | 64 characters (BBN) to 1280 (UCLA); 5 dynamic; 4 unknown |
| Initial echo mode | 9 sites "assumes terminal wants echo"; 7 unknown |
| Error detection | RADC only, by even parity; 15 no |
| Punched paper tape | 9 yes, 6 no, 1 unknown (LL) |
| Coverage gaps | 13 cells |

The headline is the first row. Every one of the eleven ASCII hosts needed a code conversion to talk to any of the five EBCDIC hosts, which is 55 of the 120 site pairs on the network: just under half. That is the problem a network-wide TELNET had to solve by choosing a transmission code, and it is why RFC 112's committee cared about the answer. The second fault line is thinner but sharper: UCSB alone ran character at a time, so it disagreed outright with each of the four line-at-a-time sites, while the eleven hosts that answered "both" could meet either. The third is the CR/NL split, with three sites taking the line on a newline character where thirteen took it on carriage return.

[Hosted static example](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc112/). It has no live Go backend; custom inputs run through the CLI. MIT licensed under the repository LICENSE.
