# RFC 98: Logger Protocol Proposal

Edwin W. Meyer, Jr. and Thomas P. Skinner of the Computer Network Group at Project MAC circulated this proposal on 11 February 1971. With the Host-to-Host Protocol specified and partly implemented, the network community's widely felt next step was a "Logger Protocol": a specification of how a host's existing logger should interface to the network so a user can log in from a console attached to another host. The authors offered a minimal set of conditions as a basis for discussion, covering only the mechanism for accomplishing login — what happens after login is deliberately left to each site, because the authors felt more experimentation was needed first.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc98.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc98.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; **updated_by: RFC123**; obsoletes: none; obsoleted_by: none. No errata URL is listed. RFC 98 endorses the Initial Connection Protocol of RFC 80 and refers to Protocol Document 1, neither of which is reproduced here. These are historical documents, not production protocol recommendations.

## Applications and exercise

Authentication-flow conformance testing against a written specification; session-lifecycle checking in a login or SSO service, where a session must not reach a privileged state without passing the states before it; protocol-trace linting for interactive network services in an interoperability suite. Selected: a three-phase login session walker that reads named event traces, walks each through RFC 98's connection, dialog and admission phases, and reports the phase before and after every event, whether the event was accepted or rejected and why, and the final outcome.

The structure checked is the one RFC 98 states. The mechanism has two parts: the **using (local) host**, to which the user's typewriter is directly connected, and the **serving (foreign) host**, which adapts its logger and command system for use through the network. A login through the network then has **three phases**:

1. The **connection phase**, in which the user's console is connected to the serving logger through the network — "the most important phase from the protocol viewpoint".
2. The **dialog phase**, a sequence of exchanges identifying the user and verifying his right to use the system. In some hosts this phase may be **minimal or non-existent**.
3. The **admission phase**, after a successful login dialog, which switches the network typewriter connections from the logger to an entity providing a command processor. In some hosts this switching may be **totally conceptual**.

For the connection phase RFC 98 endorses RFC 80's two-step process: the user's NCP sends a request for connection to the serving host logger's **contact socket**; **the logger rejects this request to free its contact socket**; as the second step the logger chooses two sockets, connects them to the user's sockets and dispatches connection requests. If the user accepts within a reasonable period the connection phase is over and the dialog phase can begin; if the user does not respond, the requests are aborted and the logger abandons the login attempt. Disconnection arises either at the serving host's volition — the logger abandons an attempt, or a logged-in user logs out — or at the using host's volition.

A trace is a name, a response deadline in ticks, two optional declarations, and an ordered list of events drawn from: `contact-request`, `contact-rejection`, `logger-connection-requests`, `user-accepts`, `user-silent`, `dialog-exchange`, `dialog-success`, `dialog-failure`, `admission`, `logout`, `abort-serving`, `abort-using`. Enforced rules, all drawn from RFC 98's own statements:

- The connection phase runs in the stated order: the contact-socket request, then the logger's freeing rejection, then the logger's connection requests, then the user's answer. **The logger's contact-socket rejection is the expected freeing step, not a failure**, and is accepted.
- The dialog phase cannot begin before the connection phase completes, and admission cannot occur without a successful login dialog. An event belonging to a later phase arriving early is a violation. A rejected event leaves the phase unchanged.
- Each `user-silent` event is one tick. The deadline boundary is **inclusive**: silence up to and including the declared deadline keeps the logger waiting, and the tick after it is the moment the requests are aborted and the logger abandons the attempt. An acceptance that is reached is therefore within the deadline; after abandonment every further event is rejected because the session has ended.
- `minimal_dialog: true` declares the dialog phase minimal or non-existent. That declaration is **honoured, not flagged**: the session passes straight from the connection phase to the admission phase, and a later dialog event is rejected because this host has no dialog to conduct.
- `conceptual_admission: true` declares the admission switch totally conceptual. That is also **accepted**; only the reason text differs from a real internal switch.
- An abort from either side ends the session: `abort-serving` abandons at the serving host's volition, `abort-using` disconnects at the using host's volition. `logout` ends a session only once the user has been admitted.

A trace that violates the phase ordering, times out or is aborted is a result with the violation recorded, not a tool error. Malformed input is an error: no traces, more than 20 traces, a trace with no events, more than 200 events in one trace, a blank trace name, an unknown event name (the error lists all twelve accepted names) and a response deadline of zero or less.

## Boundaries and tradeoffs

**There is no NCP, there are no sockets, and there is no actual authentication — the content of the dialog is deliberately out of scope, because RFC 98 itself declines to specify what follows login.** Socket identifiers, the RTS/STR/CLS control messages and their echoing closes, link numbers, the ASCII character set, transaction-block format with its code and count fields, echoplex suppression, mistake correction and the socket-ownership question of RFC 98's "Other Issues" are all unmodelled; `cmd/allocate79` and `cmd/icp80` cover the allocate-before-open rule and ICP socket arithmetic of the surrounding RFCs and are not repeated here. The deadline is counted in abstract ticks with no assigned real-world duration, because RFC 98 says only "a reasonable period" (its "Waiting" note suggests perhaps a minute). Phase names, the inclusive deadline boundary, treating a declared minimal dialog as a direct passage to admission, and holding the phase unchanged after a rejected event are educational conventions, not historical compliance. Educational model, not historical compliance. Fixed sample CLI inputs in `cmd/login98/traces.json` can be changed to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/login98 < cmd/login98/traces.json
go test -race ./cmd/login98
go vet ./cmd/login98
go build ./cmd/login98
```

The hosted page is regenerated with `go run ./cmd/login98 -html < cmd/login98/traces.json > docs/rfc98/index.html`.

Actual executed Go output of the first command, in full:

```json
{
  "results": [
    {
      "name": "Clean login: connection, dialog, admission",
      "deadline_ticks": 2,
      "minimal_dialog": false,
      "conceptual_admission": false,
      "steps": [
        {
          "step": 1,
          "event": "contact-request",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the using host's NCP sends a request for connection to the serving logger's contact socket"
        },
        {
          "step": 2,
          "event": "contact-rejection",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the logger rejects the request to free its contact socket: the expected second step, not a failure"
        },
        {
          "step": 3,
          "event": "logger-connection-requests",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the logger chooses two sockets, connects them to the user's sockets and dispatches connection requests"
        },
        {
          "step": 4,
          "event": "user-silent",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "tick 1 of silence; the logger keeps waiting, 1 of 2 ticks used"
        },
        {
          "step": 5,
          "event": "user-accepts",
          "phase_before": "connection",
          "phase_after": "dialog",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the user accepts the connection requests after 1 of 2 ticks; the connection phase is over and the dialog phase can begin"
        },
        {
          "step": 6,
          "event": "dialog-exchange",
          "phase_before": "dialog",
          "phase_after": "dialog",
          "accepted": true,
          "verdict": "accepted",
          "reason": "a dialog exchange: the logger prompts and the user replies with a name, a project or a password"
        },
        {
          "step": 7,
          "event": "dialog-exchange",
          "phase_before": "dialog",
          "phase_after": "dialog",
          "accepted": true,
          "verdict": "accepted",
          "reason": "a dialog exchange: the logger prompts and the user replies with a name, a project or a password"
        },
        {
          "step": 8,
          "event": "dialog-success",
          "phase_before": "dialog",
          "phase_after": "admission",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the login dialog completes successfully; the user's right to use the system is verified"
        },
        {
          "step": 9,
          "event": "admission",
          "phase_before": "admission",
          "phase_after": "logged in",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the network typewriter connections are switched from the logger to an entity providing a command processor"
        },
        {
          "step": 10,
          "event": "logout",
          "phase_before": "logged in",
          "phase_after": "logged out",
          "accepted": true,
          "verdict": "accepted",
          "reason": "a logged-in user logs out; the serving host deletes the network connections and stops this user's activity"
        }
      ],
      "final_phase": "logged out",
      "outcome": "logged in, then the logged-in user logged out",
      "conforms": true,
      "accepted_events": 10,
      "rejected_events": 0,
      "ticks_waited": 1,
      "accepted_within_deadline": true,
      "dialog_exchanges": 2
    },
    {
      "name": "Dialog opened before the connection phase completed",
      "deadline_ticks": 2,
      "minimal_dialog": false,
      "conceptual_admission": false,
      "steps": [
        {
          "step": 1,
          "event": "contact-request",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the using host's NCP sends a request for connection to the serving logger's contact socket"
        },
        {
          "step": 2,
          "event": "contact-rejection",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the logger rejects the request to free its contact socket: the expected second step, not a failure"
        },
        {
          "step": 3,
          "event": "dialog-exchange",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": false,
          "verdict": "rejected",
          "reason": "the dialog phase cannot begin before the connection phase completes"
        },
        {
          "step": 4,
          "event": "logger-connection-requests",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the logger chooses two sockets, connects them to the user's sockets and dispatches connection requests"
        },
        {
          "step": 5,
          "event": "user-accepts",
          "phase_before": "connection",
          "phase_after": "dialog",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the user accepts the connection requests after 0 of 2 ticks; the connection phase is over and the dialog phase can begin"
        },
        {
          "step": 6,
          "event": "dialog-success",
          "phase_before": "dialog",
          "phase_after": "admission",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the login dialog completes successfully; the user's right to use the system is verified"
        },
        {
          "step": 7,
          "event": "admission",
          "phase_before": "admission",
          "phase_after": "logged in",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the network typewriter connections are switched from the logger to an entity providing a command processor"
        }
      ],
      "final_phase": "logged in",
      "outcome": "logged in: a command processor holds the user's console",
      "conforms": false,
      "first_violation_step": 3,
      "accepted_events": 6,
      "rejected_events": 1,
      "ticks_waited": 0,
      "accepted_within_deadline": true,
      "dialog_exchanges": 0
    },
    {
      "name": "User never answers: the logger abandons the attempt",
      "deadline_ticks": 2,
      "minimal_dialog": false,
      "conceptual_admission": false,
      "steps": [
        {
          "step": 1,
          "event": "contact-request",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the using host's NCP sends a request for connection to the serving logger's contact socket"
        },
        {
          "step": 2,
          "event": "contact-rejection",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the logger rejects the request to free its contact socket: the expected second step, not a failure"
        },
        {
          "step": 3,
          "event": "logger-connection-requests",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the logger chooses two sockets, connects them to the user's sockets and dispatches connection requests"
        },
        {
          "step": 4,
          "event": "user-silent",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "tick 1 of silence; the logger keeps waiting, 1 of 2 ticks used"
        },
        {
          "step": 5,
          "event": "user-silent",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "tick 2 of silence; the logger keeps waiting, 2 of 2 ticks used"
        },
        {
          "step": 6,
          "event": "user-silent",
          "phase_before": "connection",
          "phase_after": "abandoned",
          "accepted": true,
          "verdict": "accepted",
          "reason": "tick 3 of silence passes the 2-tick deadline; the requests are aborted and the logger abandons this login attempt"
        },
        {
          "step": 7,
          "event": "user-accepts",
          "phase_before": "abandoned",
          "phase_after": "abandoned",
          "accepted": false,
          "verdict": "rejected",
          "reason": "the session has already ended (abandoned)"
        }
      ],
      "final_phase": "abandoned",
      "outcome": "abandoned: the user did not respond within the 2-tick deadline",
      "conforms": false,
      "first_violation_step": 7,
      "accepted_events": 6,
      "rejected_events": 1,
      "ticks_waited": 3,
      "accepted_within_deadline": false,
      "dialog_exchanges": 0
    },
    {
      "name": "Host declaring a minimal dialog and a conceptual admission",
      "deadline_ticks": 1,
      "minimal_dialog": true,
      "conceptual_admission": true,
      "steps": [
        {
          "step": 1,
          "event": "contact-request",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the using host's NCP sends a request for connection to the serving logger's contact socket"
        },
        {
          "step": 2,
          "event": "contact-rejection",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the logger rejects the request to free its contact socket: the expected second step, not a failure"
        },
        {
          "step": 3,
          "event": "logger-connection-requests",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the logger chooses two sockets, connects them to the user's sockets and dispatches connection requests"
        },
        {
          "step": 4,
          "event": "user-accepts",
          "phase_before": "connection",
          "phase_after": "admission",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the user accepts the connection requests after 0 of 1 ticks; the connection phase is over, and this host declares its dialog phase minimal or non-existent, so the admission phase follows directly"
        },
        {
          "step": 5,
          "event": "admission",
          "phase_before": "admission",
          "phase_after": "logged in",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the user is admitted; at this host the switch from the logger to the command processor is totally conceptual"
        },
        {
          "step": 6,
          "event": "logout",
          "phase_before": "logged in",
          "phase_after": "logged out",
          "accepted": true,
          "verdict": "accepted",
          "reason": "a logged-in user logs out; the serving host deletes the network connections and stops this user's activity"
        }
      ],
      "final_phase": "logged out",
      "outcome": "logged in, then the logged-in user logged out",
      "conforms": true,
      "accepted_events": 6,
      "rejected_events": 0,
      "ticks_waited": 0,
      "accepted_within_deadline": true,
      "dialog_exchanges": 0
    },
    {
      "name": "Failed dialog, admission refused, serving host aborts",
      "deadline_ticks": 3,
      "minimal_dialog": false,
      "conceptual_admission": false,
      "steps": [
        {
          "step": 1,
          "event": "contact-request",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the using host's NCP sends a request for connection to the serving logger's contact socket"
        },
        {
          "step": 2,
          "event": "contact-rejection",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the logger rejects the request to free its contact socket: the expected second step, not a failure"
        },
        {
          "step": 3,
          "event": "logger-connection-requests",
          "phase_before": "connection",
          "phase_after": "connection",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the logger chooses two sockets, connects them to the user's sockets and dispatches connection requests"
        },
        {
          "step": 4,
          "event": "user-accepts",
          "phase_before": "connection",
          "phase_after": "dialog",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the user accepts the connection requests after 0 of 3 ticks; the connection phase is over and the dialog phase can begin"
        },
        {
          "step": 5,
          "event": "dialog-exchange",
          "phase_before": "dialog",
          "phase_after": "dialog",
          "accepted": true,
          "verdict": "accepted",
          "reason": "a dialog exchange: the logger prompts and the user replies with a name, a project or a password"
        },
        {
          "step": 6,
          "event": "dialog-failure",
          "phase_before": "dialog",
          "phase_after": "dialog",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the login dialog fails: the user's right to use the system is not verified"
        },
        {
          "step": 7,
          "event": "admission",
          "phase_before": "dialog",
          "phase_after": "dialog",
          "accepted": false,
          "verdict": "rejected",
          "reason": "admission cannot occur without a successful login dialog, and this dialog failed"
        },
        {
          "step": 8,
          "event": "abort-serving",
          "phase_before": "dialog",
          "phase_after": "abandoned",
          "accepted": true,
          "verdict": "accepted",
          "reason": "the serving host aborts: the logger abandons this login attempt"
        }
      ],
      "final_phase": "abandoned",
      "outcome": "abandoned at the serving host's volition",
      "conforms": false,
      "first_violation_step": 7,
      "accepted_events": 7,
      "rejected_events": 1,
      "ticks_waited": 0,
      "accepted_within_deadline": true,
      "dialog_exchanges": 1
    }
  ]
}
```

Tests are table-driven in `model_test.go` and assert the phase before and after every step, the accept/reject verdict of each, the first-violation index, the tick count, the deadline boundary either side, the declared minimal-dialog and conceptual-admission options, the contact-socket rejection as the expected freeing step, both aborts, trace independence, the maximum bounds and every rejection listed above.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc98/) is static saved Go output, not a live backend.
