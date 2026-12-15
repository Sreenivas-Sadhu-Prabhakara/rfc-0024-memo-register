package main

import (
	"fmt"
	"html/template"
	"strings"
)

// Money is a fixed-point integer amount in millicents (1/100000 of a US dollar).
// Charges are never accumulated in binary floating point.
type Money int64

func (m Money) String() string { return fmt.Sprintf("$%d.%05d", int64(m)/100000, int64(m)%100000) }

const (
	maxRate          = 1000000 // millicents per unit
	maxCPUSeconds    = 100000  // per job
	maxIORequests    = 1000000 // per job
	maxRegionBytes   = 1000000000
	maxDiskKilobytes = 10000
	maxDiskMonths    = 120
	maxJobs          = 100
)

// Rates are supplied by the caller. RFC 90 names t, I and R as the charging
// variables but deliberately withholds the schedule itself, so no rate here is
// ever defaulted, hardcoded or invented.
type Rates struct {
	CPUSecond   Money  `json:"cpu_millicents_per_second"`
	IORequest   Money  `json:"io_millicents_per_request"`
	RegionKB    Money  `json:"region_millicents_per_kilobyte"`
	DiskKBMonth Money  `json:"disk_millicents_per_kilobyte_month"`
	Note        string `json:"note,omitempty"`
}
type Job struct {
	Name          string `json:"name"`
	CPUSeconds    int64  `json:"cpu_seconds"`
	IORequests    int64  `json:"io_requests"`
	RegionBytes   int64  `json:"region_bytes"`
	PrimeTime     bool   `json:"prime_time"`
	DiskKilobytes int64  `json:"disk_kilobytes,omitempty"`
	DiskMonths    int64  `json:"disk_months,omitempty"`
}
type Scenario struct {
	Rates              *Rates `json:"rates"`
	PrimeRegionBytes   int64  `json:"prime_time_region_limit_bytes"`
	RegionCeilingBytes int64  `json:"region_ceiling_bytes"`
	Jobs               []Job  `json:"jobs"`
}
type JobResult struct {
	Job
	RegionKilobytes int64  `json:"region_kilobytes"`
	Decision        string `json:"decision"`
	Reason          string `json:"reason"`
	CPUCharge       Money  `json:"cpu_charge_millicents"`
	IOCharge        Money  `json:"io_charge_millicents"`
	RegionCharge    Money  `json:"region_charge_millicents"`
	DiskCharge      Money  `json:"disk_charge_millicents"`
	Total           Money  `json:"total_charge_millicents"`
}
type Component struct {
	Name             string `json:"name"`
	Charge           Money  `json:"charge_millicents"`
	ShareBasisPoints int64  `json:"share_basis_points"`
}
type Report struct {
	Rates              Rates       `json:"rates"`
	PrimeRegionBytes   int64       `json:"prime_time_region_limit_bytes"`
	RegionCeilingBytes int64       `json:"region_ceiling_bytes"`
	Jobs               []JobResult `json:"jobs"`
	Admitted           int         `json:"admitted_count"`
	Deferred           int         `json:"deferred_count"`
	Rejected           int         `json:"rejected_count"`
	Components         []Component `json:"components"`
	Total              Money       `json:"total_charge_millicents"`
}

// Percent renders a truncated basis-point share; four truncated shares can sum
// to slightly under 100%.
func (c Component) Percent() string {
	return fmt.Sprintf("%d.%02d%%", c.ShareBasisPoints/100, c.ShareBasisPoints%100)
}

const (
	admitted = "admitted"
	deferred = "deferred out of prime time"
	rejected = "rejected above the ceiling"
)

func plan(s Scenario) (Report, error) {
	if s.Rates == nil {
		return Report{}, fmt.Errorf("rate schedule missing: RFC 90 withholds CCN's schedule, so rates must be supplied as input")
	}
	rates := *s.Rates
	for _, rate := range []Money{rates.CPUSecond, rates.IORequest, rates.RegionKB, rates.DiskKBMonth} {
		if rate < 0 || rate > maxRate {
			return Report{}, fmt.Errorf("each rate must be 0..%d millicents per unit", maxRate)
		}
	}
	if len(rates.Note) > 300 {
		return Report{}, fmt.Errorf("rate schedule note exceeds 300 bytes")
	}
	if s.RegionCeilingBytes < 1 || s.RegionCeilingBytes > maxRegionBytes || s.PrimeRegionBytes < 0 || s.PrimeRegionBytes > s.RegionCeilingBytes {
		return Report{}, fmt.Errorf("need 0 <= prime-time region limit <= region ceiling, ceiling 1..%d bytes", maxRegionBytes)
	}
	if len(s.Jobs) < 1 || len(s.Jobs) > maxJobs {
		return Report{}, fmt.Errorf("expected 1..%d jobs", maxJobs)
	}
	r := Report{Rates: rates, PrimeRegionBytes: s.PrimeRegionBytes, RegionCeilingBytes: s.RegionCeilingBytes, Jobs: []JobResult{}}
	for _, j := range s.Jobs {
		if j.Name == "" || strings.TrimSpace(j.Name) != j.Name || len(j.Name) > 100 {
			return Report{}, fmt.Errorf("job name must be non-blank, trimmed and at most 100 bytes")
		}
		if j.CPUSeconds < 0 || j.CPUSeconds > maxCPUSeconds || j.IORequests < 0 || j.IORequests > maxIORequests {
			return Report{}, fmt.Errorf("job %q: CPU seconds 0..%d and I/O requests 0..%d", j.Name, maxCPUSeconds, maxIORequests)
		}
		if j.RegionBytes < 1 || j.RegionBytes > maxRegionBytes {
			return Report{}, fmt.Errorf("job %q: region size must be 1..%d bytes", j.Name, maxRegionBytes)
		}
		if j.DiskKilobytes < 0 || j.DiskKilobytes > maxDiskKilobytes || j.DiskMonths < 0 || j.DiskMonths > maxDiskMonths {
			return Report{}, fmt.Errorf("job %q: disk kilobytes 0..%d and months 0..%d", j.Name, maxDiskKilobytes, maxDiskMonths)
		}
		row := JobResult{Job: j, RegionKilobytes: (j.RegionBytes + 1023) / 1024}
		switch {
		case j.RegionBytes > s.RegionCeilingBytes:
			row.Decision, row.Reason = rejected, fmt.Sprintf("region %d bytes is above the %d-byte ceiling CCN can run at all; nothing runs, so nothing is charged", j.RegionBytes, s.RegionCeilingBytes)
			r.Rejected++
		case j.PrimeTime && j.RegionBytes > s.PrimeRegionBytes:
			row.Decision, row.Reason = deferred, fmt.Sprintf("region %d bytes is over the %d-byte prime-time limit; it runs outside prime time and is charged", j.RegionBytes, s.PrimeRegionBytes)
			r.Deferred++
		default:
			row.Decision = admitted
			if j.PrimeTime {
				row.Reason = fmt.Sprintf("region %d bytes is within the %d-byte prime-time limit", j.RegionBytes, s.PrimeRegionBytes)
			} else {
				row.Reason = fmt.Sprintf("submitted outside prime time; region %d bytes is within the %d-byte ceiling", j.RegionBytes, s.RegionCeilingBytes)
			}
			r.Admitted++
		}
		if row.Decision != rejected {
			row.CPUCharge = Money(j.CPUSeconds) * rates.CPUSecond
			row.IOCharge = Money(j.IORequests) * rates.IORequest
			row.RegionCharge = Money(row.RegionKilobytes) * rates.RegionKB
			row.DiskCharge = Money(j.DiskKilobytes) * Money(j.DiskMonths) * rates.DiskKBMonth
			row.Total = row.CPUCharge + row.IOCharge + row.RegionCharge + row.DiskCharge
		}
		r.Total += row.Total
		r.Jobs = append(r.Jobs, row)
	}
	var cpu, io, region, disk Money
	for _, row := range r.Jobs {
		cpu, io, region, disk = cpu+row.CPUCharge, io+row.IOCharge, region+row.RegionCharge, disk+row.DiskCharge
	}
	for _, c := range []Component{{"CPU time (t)", cpu, 0}, {"I/O requests (I)", io, 0}, {"Core region (R)", region, 0}, {"Disk storage", disk, 0}} {
		if r.Total > 0 {
			c.ShareBasisPoints = int64(c.Charge) * 10000 / int64(r.Total)
		}
		r.Components = append(r.Components, c)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 90 · CCN batch admission and charging</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}.warn{background:#fff3cd;border:1px solid #d9b200;padding:1rem;border-radius:4px}</style>
<h1>RFC 90 · CCN batch admission and charging</h1>
<p>In January 1971 R. T. Braden described UCLA's Campus Computing Network offering its IBM 360/91 to the ARPA Network as a "Service Center" host: send a batch job in over the network, have it run among the campus's own work, and get the printed output back. Under "Special Considerations" the memo sets out the operating rules a remote submitter had to live with. CCN could easily run a batch job needing up to <strong>3 million bytes</strong> of core, but a job over <strong>600K bytes</strong> would normally not run during prime time. Permanent disk space was charged at about 5 cents per kilobyte per month. Batch charges themselves were based on three measured quantities: <strong>t</strong> (CPU time), <strong>I</strong> (number of I/O requests) and <strong>R</strong> (core memory region size).</p>
<p>This page sorts each submitted job into one of three outcomes under those rules — admitted, deferred out of prime time, or rejected as too large to run at all — and prices the ones that run from the three components plus any disk held.</p>
<p class="warn"><strong>The rates below are illustrative placeholders, not CCN's 1971 prices.</strong> RFC 90 gives the charging variables but not the schedule: the real figures had to be requested from CCN's User Relations Supervisor, and they are not in the public document. Every rate used here came from the input file and none is built into the program.{{with .Rates.Note}} Input file note: {{.}}{{end}}</p>
<p>Rate schedule supplied: CPU {{.Rates.CPUSecond}} per second · I/O {{.Rates.IORequest}} per request · region {{.Rates.RegionKB}} per kilobyte · disk {{.Rates.DiskKBMonth}} per kilobyte-month. Prime-time region limit: {{.PrimeRegionBytes}} bytes (a job exactly at the limit still runs). Region ceiling: {{.RegionCeilingBytes}} bytes (a job exactly at the ceiling still runs).</p>
<p>Admitted: {{.Admitted}} · Deferred out of prime time: {{.Deferred}} · Rejected above the ceiling: {{.Rejected}} · Total charge: {{.Total}}</p>
<table><thead><tr><th>Job</th><th>Decision</th><th>Reason</th><th>t · I · R</th><th>CPU</th><th>I/O</th><th>Region</th><th>Disk</th><th>Total</th></tr></thead><tbody>
{{range .Jobs}}<tr><td>{{.Name}}</td><td>{{.Decision}}</td><td>{{.Reason}}</td><td>{{.CPUSeconds}} s · {{.IORequests}} req · {{.RegionBytes}} B ({{.RegionKilobytes}} KB){{if .PrimeTime}} · prime time{{else}} · off prime{{end}}{{if .DiskKilobytes}} · {{.DiskKilobytes}} KB for {{.DiskMonths}} months{{end}}</td><td>{{.CPUCharge}}</td><td>{{.IOCharge}}</td><td>{{.RegionCharge}}</td><td>{{.DiskCharge}}</td><td>{{.Total}}</td></tr>{{end}}</tbody></table>
<h2>Where the charge comes from</h2>
<table><thead><tr><th>Component</th><th>Charge</th><th>Share of total</th></tr></thead><tbody>
{{range .Components}}<tr><td>{{.Name}}</td><td>{{.Charge}}</td><td>{{.Percent}}</td></tr>{{end}}</tbody></table>
<p>The four component charges sum exactly to the total; the shares are truncated basis points and can sum to slightly under 100%. Money is held as whole millicents (hundred-thousandths of a dollar) throughout, never as binary floating point.</p>
<p>A rejected job is a result, not an error: it is reported with its reason and charged nothing, because nothing runs. A deferred job is charged, because it still runs — just not during prime time. Region size is billed per kilobyte rounded up, and the retention period n for limited-time storage is an input here because RFC 90 leaves the published number unstated.</p>
<p>RFC 90 describes hardware, software and operating rules at one 1971 service centre. This admission-and-charging model is an educational analogy, not CCN's billing system, not a rate quotation and not a historical reconstruction. No job is actually run.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc90.txt">Official RFC 90</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
