# RFC 90: CCN as a Network Service Center

R. T. Braden wrote this memo on 25 January 1971 to tell the ARPA Network what UCLA's Campus Computing Network was about to offer it. CCN ran an IBM 360/91 with 4 million bytes of fast core, and planned to join the network as a host of the "Service Center" type: a remote site could submit a batch job over NETRJS, have it run among the campus's own work, and get the print and punch output back. Most of the memo is an inventory of hardware, compilers and interactive systems, but its "Special Considerations" section states the operating rules a remote submitter actually had to plan around — how much core a batch job could ask for, when a large job would and would not run, what disk space cost, and which measured quantities the batch charge was computed from.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc90.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc90.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. An [errata page](https://www.rfc-editor.org/errata/rfc90) is listed; it does not alter the admission limits this lab applies. These are historical documents, not production protocol recommendations.

## Applications and exercise

Cloud batch cost estimation from per-unit rates; admission control that defers oversized work to an off-peak window; capacity planning where a hard resource ceiling and a softer peak-hours ceiling coexist. Selected: a batch job admission and charging model that applies the RFC's two region limits — a 600K-byte prime-time limit and a 3-million-byte absolute ceiling — to a list of jobs, then prices the ones that run from t (CPU time), I (I/O requests) and R (core region size) plus any permanent disk held, using a rate schedule supplied entirely as input.

**The rates in the sample file are illustrative placeholders, not CCN's 1971 prices.** RFC 90 names t, I and R as the charging variables but deliberately withholds the schedule itself: the real figures had to be requested from Mr. Kenneth Tom, User Relations Supervisor at CCN, and are not in the public document. No rate is hardcoded or defaulted in the program; a scenario without a rate schedule is an error, not a priced report.

## Boundaries and tradeoffs

The rate schedule is input because the RFC withholds it, and the only money figure the RFC does quote — about 5 cents per kilobyte per month of disk — is still read from the input rather than built in. No job is actually run; nothing here measures a real CPU, channel or disk. Money is whole-integer fixed point throughout: every amount is an `int64` count of millicents (hundred-thousandths of a dollar), multiplied and summed as integers, so no charge is ever accumulated in binary floating point. Region size is billed per kilobyte rounded up, and the RFC does not state how R entered the charge, so a flat per-region-kilobyte rate is this lab's stated modelling choice rather than CCN's formula. The published retention period n for the 100 M bytes of limited-time storage is an input here (as months held per job), because the RFC says only that n is a published number and never gives it. A rejected job is charged nothing because nothing runs; a deferred job is charged in full, because it still runs, just not during prime time. Both region boundaries fall on the running side: the RFC says jobs *over* 600K normally will not run in prime time and that *up to* 3 million bytes runs easily, so 614400 and 3000000 bytes are both admissible and one byte more is not. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/batch90 < cmd/batch90/jobs.json
go test -race ./cmd/batch90
go vet ./cmd/batch90
go build ./cmd/batch90
```

Actual executed Go output:

```json
{
  "rates": {
    "cpu_millicents_per_second": 250000,
    "io_millicents_per_request": 300,
    "region_millicents_per_kilobyte": 1200,
    "disk_millicents_per_kilobyte_month": 5000,
    "note": "ILLUSTRATIVE PLACEHOLDERS, NOT CCN's 1971 PRICES. RFC 90 names t, I and R as the charging variables but withholds the schedule, which had to be requested from CCN's User Relations Supervisor. Only the 5 cents per kilobyte-month disk figure is quoted in the RFC itself."
  },
  "prime_time_region_limit_bytes": 614400,
  "region_ceiling_bytes": 3000000,
  "jobs": [
    {
      "name": "QUICKRUN FORTRAN G compile",
      "cpu_seconds": 4,
      "io_requests": 120,
      "region_bytes": 131072,
      "prime_time": true,
      "region_kilobytes": 128,
      "decision": "admitted",
      "reason": "region 131072 bytes is within the 614400-byte prime-time limit",
      "cpu_charge_millicents": 1000000,
      "io_charge_millicents": 36000,
      "region_charge_millicents": 153600,
      "disk_charge_millicents": 0,
      "total_charge_millicents": 1189600
    },
    {
      "name": "URSA source listing with permanent files",
      "cpu_seconds": 2,
      "io_requests": 40,
      "region_bytes": 262144,
      "prime_time": false,
      "disk_kilobytes": 512,
      "disk_months": 3,
      "region_kilobytes": 256,
      "decision": "admitted",
      "reason": "submitted outside prime time; region 262144 bytes is within the 3000000-byte ceiling",
      "cpu_charge_millicents": 500000,
      "io_charge_millicents": 12000,
      "region_charge_millicents": 307200,
      "disk_charge_millicents": 7680000,
      "total_charge_millicents": 8499200
    },
    {
      "name": "Floating-point reduction exactly at the prime-time limit",
      "cpu_seconds": 95,
      "io_requests": 310,
      "region_bytes": 614400,
      "prime_time": true,
      "region_kilobytes": 600,
      "decision": "admitted",
      "reason": "region 614400 bytes is within the 614400-byte prime-time limit",
      "cpu_charge_millicents": 23750000,
      "io_charge_millicents": 93000,
      "region_charge_millicents": 720000,
      "disk_charge_millicents": 0,
      "total_charge_millicents": 24563000
    },
    {
      "name": "One-megabyte matrix run submitted at noon",
      "cpu_seconds": 420,
      "io_requests": 2600,
      "region_bytes": 1048576,
      "prime_time": true,
      "region_kilobytes": 1024,
      "decision": "deferred out of prime time",
      "reason": "region 1048576 bytes is over the 614400-byte prime-time limit; it runs outside prime time and is charged",
      "cpu_charge_millicents": 105000000,
      "io_charge_millicents": 780000,
      "region_charge_millicents": 1228800,
      "disk_charge_millicents": 0,
      "total_charge_millicents": 107008800
    },
    {
      "name": "Overnight 2.9 MB simulation holding scratch files",
      "cpu_seconds": 900,
      "io_requests": 5400,
      "region_bytes": 2900000,
      "prime_time": false,
      "disk_kilobytes": 2048,
      "disk_months": 12,
      "region_kilobytes": 2833,
      "decision": "admitted",
      "reason": "submitted outside prime time; region 2900000 bytes is within the 3000000-byte ceiling",
      "cpu_charge_millicents": 225000000,
      "io_charge_millicents": 1620000,
      "region_charge_millicents": 3399600,
      "disk_charge_millicents": 122880000,
      "total_charge_millicents": 352899600
    },
    {
      "name": "3.5 MB request above anything the Model 91 will run",
      "cpu_seconds": 10,
      "io_requests": 50,
      "region_bytes": 3500000,
      "prime_time": true,
      "region_kilobytes": 3418,
      "decision": "rejected above the ceiling",
      "reason": "region 3500000 bytes is above the 3000000-byte ceiling CCN can run at all; nothing runs, so nothing is charged",
      "cpu_charge_millicents": 0,
      "io_charge_millicents": 0,
      "region_charge_millicents": 0,
      "disk_charge_millicents": 0,
      "total_charge_millicents": 0
    }
  ],
  "admitted_count": 4,
  "deferred_count": 1,
  "rejected_count": 1,
  "components": [
    {
      "name": "CPU time (t)",
      "charge_millicents": 355250000,
      "share_basis_points": 7188
    },
    {
      "name": "I/O requests (I)",
      "charge_millicents": 2541000,
      "share_basis_points": 51
    },
    {
      "name": "Core region (R)",
      "charge_millicents": 5809200,
      "share_basis_points": 117
    },
    {
      "name": "Disk storage",
      "charge_millicents": 130560000,
      "share_basis_points": 2642
    }
  ],
  "total_charge_millicents": 494160200
}
```

Input is one JSON object: a `rates` schedule (four per-unit rates in millicents, each 0..1000000, plus an optional note), `prime_time_region_limit_bytes` and `region_ceiling_bytes` (ceiling 1..1000000000, limit 0..ceiling), and 1..100 `jobs`. Each job needs a non-blank trimmed name of at most 100 bytes, `cpu_seconds` 0..100000, `io_requests` 0..1000000, `region_bytes` 1..1000000000, a `prime_time` flag, and optionally `disk_kilobytes` 0..10000 held for `disk_months` 0..120. Those bounds keep every product and the 10000x basis-point share arithmetic inside int64. Unknown fields, trailing JSON, input over 64 KiB and any out-of-range value exit nonzero; deferred and rejected jobs are reported and exit zero. Tests are in model_test.go and cover both region boundaries byte by byte, the same job admitted off prime and deferred during it, hand-computed charge arithmetic, multi-month disk charges, zero-I/O jobs, component charges summing to the total, a rejection being charged nothing, and every validation error.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc90/) is static saved Go output, not a live backend.
