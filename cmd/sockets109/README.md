# RFC 109: Level III Server Protocol for the Lincoln Laboratory 360/67 Host

J. Winett of MIT Lincoln Laboratory circulated this note on 24 March 1971 to tell the network how to reach a CP-67 virtual machine on the Laboratory's IBM 360/67. Finish the login and you have a 360 virtual machine with a virtual 1052 online console, and attached to it a virtual card reader, a card punch, a line printer and a number of disk storage devices; most users ran a standard 360 with 256K bytes of virtual memory under the CMS conversational monitor system. Getting there began with a single socket number. The LOGGER sat enabled and waiting for an RTS control command for socket X'0A 0000 01', the note mapped network userids and passwords onto valid CP-67 ones through a LOGGER FILE, and a shared NET account with password ARPA let visitors try the system out. The note then specifies the SERVER's line-at-a-time behaviour, the X'80' prompting and interrupt codes, the INS pairing that synchronises an interrupt, and full EBCDIC/ASCII graphic and control code tables.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc109.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc109.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy, author J. Winett; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

This repository already covers neighbouring ground. `cmd/icp80` is RFC 80's ICP socket assignment, with the even-SS rule and the reserved socket pairs; `cmd/datatype93` is RFC 93's correction to ICP message framing, the data type code that precedes the even 32 bit number. Neither is modified or repeated here. This lab is about something else: the **internal structure of one socket identifier**, which RFC 109 is unusually explicit about, and the admission queue sitting in front of the LOGGER's single ICP socket. No parity check and no message framing check appears below.

## Applications and exercise

Decoding a packed binary identifier into its fields and proving the widths still add up after someone widens one; validating that a resource identifier's tenant or region prefix matches the host it is claimed for, instead of trusting the caller; modelling a single-server connection admission queue, where requests stack while the one listener is busy and each admitted caller is handed a fresh private endpoint. Selected: a **socket identifier decoder and ICP queue walker**.

RFC 109 writes the LOGGER's ICP socket as X'0A 0000 01' and then decomposes it: home X'0A', user X'0000', tag X'01' (send gender). That is an 8 bit home, a 16 bit user and an 8 bit tag. The lab walks those three widths in order, accumulates each field's bit offset, and reports the total the walk arrives at; the note separately calls a socket ID "32 bit", so the computed total is asserted against 32 in the report (`computed_bits_match_rfc_32`) and in a test rather than being typed in as a constant. Each identifier may be given as four hex octets, spaces allowed so the RFC's own `0A 0000 01` spelling works, or as explicit `home`, `user` and `tag` values; the two forms are inverses of each other and a test checks they agree.

The tag carries the socket's gender. RFC 109 gives exactly one tag a meaning, X'01' for send, so the lab reports the send gender for X'01' and reports every other tag as **undefined** with a finding explaining why. It does not invent a receive tag, even though a receive socket obviously has one. A socket may also declare the host it is claimed for; if the decoded home disagrees, that is reported as a finding too.

The queue walk replays what the note describes. Requests for connection on the ICP socket are **stacked until it becomes free**, because there is one socket and one caller at a time. When the LOGGER is willing to serve another network user, the 32 bit socket ID of a receive socket is sent over that initial connection and the ICP socket is then released; when it is not willing, it does not complete the initial connection and closes it. So the trace takes three events: `request` stacks a caller, `service` serves the longest-waiting one and hands back a receive socket ID, `refuse` closes the longest-waiting one without completing it. Each step reports the queue depth before and after, who is being served, the receive socket handed out and whether the ICP socket was released; the run reports the maximum queue depth, how many were served, how many were refused, and anyone still waiting at the end.

Findings are not errors. An undefined tag, a home that disagrees with its claimed host, and a request still waiting when the trace ends are all reported and the program still exits zero, so the committed sample can show all three.

## Boundaries and tradeoffs

There is no Network Control Program, no CP-67, and no virtual machine is created. No RTS is sent or received, no connection is opened, no data type byte is exchanged and no login is attempted; the lab decodes numbers and replays a queue on paper. Only the tags RFC 109 defines are interpreted, which is one: X'01', send. The rest of the level III command set is out of scope — the data type byte (X'01' for 7 bit ASCII in 8 bit bytes, X'02' for 8 bit EBCDIC) and the `LINCOLN LABORATORY CP-67 ONLINE` greeting, the LOGGER FILE userid and password mapping, the BYP/RES password suppression and its conversion to X'FF', the SERVER's line buffering, the X'80' prompting and interrupt codes, the INS pairing and the warning line, and the whole EBCDIC/ASCII graphic and control code comparison in Figures 1 to 4.

Mine, not the RFC's, and marked as such: the three event names `request`, `service` and `refuse` and the rule that each acts on the longest-waiting request; treating a `refuse` as also releasing the ICP socket, which follows from the note closing the connection but is not spelled out as a release; requiring `service` to carry a receive socket ID and forbidding one on the other two events; the 50-identifier and 50-event limits and the 100 byte name limit; accepting spaces inside a hex identifier; and reading the three fields most significant first, home then user then tag, which is the order the note writes X'0A 0000 01' in but not a byte order it states. RFC 109 does not say how long the LOGGER holds the ICP socket or how deep the stack may get, so the walk imposes no depth limit of its own beyond the event count.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/sockets109 < cmd/sockets109/scenario.json
go run ./cmd/sockets109 -html < cmd/sockets109/scenario.json > docs/rfc109/index.html
go test -race ./cmd/sockets109
go vet ./cmd/sockets109
```

Actual executed Go output:

```json
{
  "socket_id_layout": [
    {
      "name": "home",
      "bit_offset": 0,
      "bit_width": 8
    },
    {
      "name": "user",
      "bit_offset": 8,
      "bit_width": 16
    },
    {
      "name": "tag (gender)",
      "bit_offset": 24,
      "bit_width": 8
    }
  ],
  "computed_socket_bits": 32,
  "computed_bits_match_rfc_32": true,
  "logger_icp_socket": "0A000001",
  "sockets": [
    {
      "name": "The LOGGER's ICP socket, waiting for an RTS",
      "socket_id": "0A000001",
      "home": 10,
      "user": 0,
      "tag": 1,
      "fields": [
        {
          "name": "home",
          "bit_offset": 0,
          "bit_width": 8
        },
        {
          "name": "user",
          "bit_offset": 8,
          "bit_width": 16
        },
        {
          "name": "tag (gender)",
          "bit_offset": 24,
          "bit_width": 8
        }
      ],
      "total_bits": 32,
      "gender": "send",
      "gender_defined": true,
      "is_logger_icp_socket": true,
      "claimed_host": 10,
      "home_matches_claimed_host": true
    },
    {
      "name": "Send socket of a user pair at Lincoln Laboratory",
      "socket_id": "0A000101",
      "home": 10,
      "user": 1,
      "tag": 1,
      "fields": [
        {
          "name": "home",
          "bit_offset": 0,
          "bit_width": 8
        },
        {
          "name": "user",
          "bit_offset": 8,
          "bit_width": 16
        },
        {
          "name": "tag (gender)",
          "bit_offset": 24,
          "bit_width": 8
        }
      ],
      "total_bits": 32,
      "gender": "send",
      "gender_defined": true,
      "is_logger_icp_socket": false,
      "claimed_host": 10,
      "home_matches_claimed_host": true
    },
    {
      "name": "Its receive socket: RFC 109 names no tag for this gender",
      "socket_id": "0A000100",
      "home": 10,
      "user": 1,
      "tag": 0,
      "fields": [
        {
          "name": "home",
          "bit_offset": 0,
          "bit_width": 8
        },
        {
          "name": "user",
          "bit_offset": 8,
          "bit_width": 16
        },
        {
          "name": "tag (gender)",
          "bit_offset": 24,
          "bit_width": 8
        }
      ],
      "total_bits": 32,
      "gender": "undefined",
      "gender_defined": false,
      "is_logger_icp_socket": false,
      "claimed_host": 10,
      "home_matches_claimed_host": true,
      "findings": [
        "tag X'00' is not a gender RFC 109 defines; the note gives only X'01' (send), so the gender is reported undefined rather than guessed"
      ]
    },
    {
      "name": "Claimed for Lincoln Laboratory but carrying another home",
      "socket_id": "1F000201",
      "home": 31,
      "user": 2,
      "tag": 1,
      "fields": [
        {
          "name": "home",
          "bit_offset": 0,
          "bit_width": 8
        },
        {
          "name": "user",
          "bit_offset": 8,
          "bit_width": 16
        },
        {
          "name": "tag (gender)",
          "bit_offset": 24,
          "bit_width": 8
        }
      ],
      "total_bits": 32,
      "gender": "send",
      "gender_defined": true,
      "is_logger_icp_socket": false,
      "claimed_host": 10,
      "home_matches_claimed_host": false,
      "findings": [
        "home X'1F' does not match the host X'0A' this socket is claimed for"
      ]
    },
    {
      "name": "Every field at its maximum, given as fields rather than hex",
      "socket_id": "FFFFFFFF",
      "home": 255,
      "user": 65535,
      "tag": 255,
      "fields": [
        {
          "name": "home",
          "bit_offset": 0,
          "bit_width": 8
        },
        {
          "name": "user",
          "bit_offset": 8,
          "bit_width": 16
        },
        {
          "name": "tag (gender)",
          "bit_offset": 24,
          "bit_width": 8
        }
      ],
      "total_bits": 32,
      "gender": "undefined",
      "gender_defined": false,
      "is_logger_icp_socket": false,
      "findings": [
        "tag X'FF' is not a gender RFC 109 defines; the note gives only X'01' (send), so the gender is reported undefined rather than guessed"
      ]
    }
  ],
  "queue_steps": [
    {
      "step": 1,
      "event": "request",
      "who": "UCLA user",
      "queue_depth_before": 0,
      "queue_depth_after": 1,
      "icp_socket_released": false,
      "note": "UCLA user requests a connection; nothing is ahead of it"
    },
    {
      "step": 2,
      "event": "request",
      "who": "SRI user",
      "queue_depth_before": 1,
      "queue_depth_after": 2,
      "icp_socket_released": false,
      "note": "SRI user is stacked behind 1 earlier request(s) until the ICP socket becomes free"
    },
    {
      "step": 3,
      "event": "request",
      "who": "Utah user",
      "queue_depth_before": 2,
      "queue_depth_after": 3,
      "icp_socket_released": false,
      "note": "Utah user is stacked behind 2 earlier request(s) until the ICP socket becomes free"
    },
    {
      "step": 4,
      "event": "service",
      "queue_depth_before": 3,
      "queue_depth_after": 2,
      "serving": "UCLA user",
      "receive_socket_handed_out": "0A000100",
      "icp_socket_released": true,
      "note": "the LOGGER will serve UCLA user: receive socket X'0A000100' is sent over the initial connection and the ICP socket is released"
    },
    {
      "step": 5,
      "event": "service",
      "queue_depth_before": 2,
      "queue_depth_after": 1,
      "serving": "SRI user",
      "receive_socket_handed_out": "0A000200",
      "icp_socket_released": true,
      "note": "the LOGGER will serve SRI user: receive socket X'0A000200' is sent over the initial connection and the ICP socket is released"
    },
    {
      "step": 6,
      "event": "refuse",
      "queue_depth_before": 1,
      "queue_depth_after": 0,
      "serving": "Utah user",
      "icp_socket_released": true,
      "note": "the LOGGER will not serve Utah user: the initial connection is closed without being completed and the ICP socket is released"
    },
    {
      "step": 7,
      "event": "request",
      "who": "RAND user",
      "queue_depth_before": 0,
      "queue_depth_after": 1,
      "icp_socket_released": false,
      "note": "RAND user requests a connection; nothing is ahead of it"
    }
  ],
  "max_queue_depth": 3,
  "served": 2,
  "refused": 1,
  "still_waiting": [
    "RAND user"
  ]
}
```

Tests are in model_test.go. They cover X'0A000001' decoding to home 0x0A, user 0x0000 and tag 0x01 with the send gender, in three spellings, with all three field offsets and widths asserted; the field widths summing to 32 by walk, by layout total and in the report; six tags the note does not define all reported undefined while X'01' stays defined; the maximum field values 0xFF, 0xFFFF and 0xFF accepted as X'FFFFFFFF' with the hex and field forms agreeing; a home that disagrees with its claimed host reported as a finding, and no comparison made when no host is claimed; three requests arriving before any service then served in arrival order with maximum depth 3 and every per-step depth asserted; a refusal plus two requests left waiting at the end; thirty-four rejections including malformed hex, a signed hex string, three and five octets, every field bound, an unknown event name, a service and a refuse on an empty queue, a service after the queue drains, and the 50-item boundaries themselves accepted; HTML escaping; and the CLI's JSON and HTML paths with unknown fields rejected.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc109/) is static saved Go output, not a live backend; custom input runs through the CLI.
