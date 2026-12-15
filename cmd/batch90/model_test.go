package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

// sampleRates are illustrative test fixtures, not CCN's 1971 prices.
func sampleRates() Rates {
	return Rates{CPUSecond: 250000, IORequest: 300, RegionKB: 1200, DiskKBMonth: 5000}
}
func scenario(jobs ...Job) Scenario {
	r := sampleRates()
	return Scenario{Rates: &r, PrimeRegionBytes: 614400, RegionCeilingBytes: 3000000, Jobs: jobs}
}
func job(region int64, prime bool) Job {
	return Job{Name: "case", CPUSeconds: 1, IORequests: 1, RegionBytes: region, PrimeTime: prime}
}
func only(t *testing.T, s Scenario) JobResult {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r.Jobs[0]
}

// The RFC says jobs *over* 600K will normally not run in prime time and that up
// to 3 million bytes runs easily, so both boundaries fall on the running side.
func TestAdmissionBoundaries(t *testing.T) {
	for _, c := range []struct {
		name     string
		region   int64
		prime    bool
		decision string
	}{
		{"exactly at the 600K prime-time threshold", 614400, true, admitted},
		{"one byte over the prime-time threshold", 614401, true, deferred},
		{"one byte over the threshold, off prime", 614401, false, admitted},
		{"exactly at the 3 MB ceiling", 3000000, false, admitted},
		{"at the ceiling during prime time", 3000000, true, deferred},
		{"one byte over the ceiling", 3000001, false, rejected},
		{"one byte over the ceiling in prime time", 3000001, true, rejected},
		{"smallest possible region", 1, true, admitted},
	} {
		if got := only(t, scenario(job(c.region, c.prime))).Decision; got != c.decision {
			t.Fatalf("%s: got %q want %q", c.name, got, c.decision)
		}
	}
}

// The same job is admitted off prime and deferred during it.
func TestSameJobDeferredOnlyDuringPrimeTime(t *testing.T) {
	off := only(t, scenario(job(1048576, false)))
	on := only(t, scenario(job(1048576, true)))
	if off.Decision != admitted || on.Decision != deferred {
		t.Fatal(off.Decision, on.Decision)
	}
	if off.Total != on.Total || off.Total != 250000+300+1024*1200 {
		t.Fatal("deferral must not change the charge", off.Total, on.Total)
	}
}

func TestChargeArithmetic(t *testing.T) {
	for _, c := range []struct {
		name                         string
		j                            Job
		kilobytes                    int64
		cpu, io, region, disk, total Money
	}{
		// 4 s x $2.50 = $10.00; 120 req x $0.003 = $0.36; 128 KB x $0.012 = $1.536.
		{"hand-computed compile", Job{Name: "c", CPUSeconds: 4, IORequests: 120, RegionBytes: 131072, PrimeTime: true},
			128, 1000000, 36000, 153600, 0, 1189600},
		// 512 KB x 3 months x 5 cents = $76.80, on top of 2 s and 40 requests.
		{"disk held for three months", Job{Name: "c", CPUSeconds: 2, IORequests: 40, RegionBytes: 262144, DiskKilobytes: 512, DiskMonths: 3},
			256, 500000, 12000, 307200, 7680000, 8499200},
		// 2048 KB x 12 months x 5 cents = $1228.80.
		{"disk held for twelve months", Job{Name: "c", CPUSeconds: 0, IORequests: 0, RegionBytes: 1024, DiskKilobytes: 2048, DiskMonths: 12},
			1, 0, 0, 1200, 122880000, 122881200},
		{"zero I/O requests", Job{Name: "c", CPUSeconds: 3, IORequests: 0, RegionBytes: 2048, PrimeTime: true},
			2, 750000, 0, 2400, 0, 752400},
		// Region kilobytes round up: 2900000 bytes is 2832.03 KB.
		{"partial kilobyte rounds up", Job{Name: "c", CPUSeconds: 0, IORequests: 0, RegionBytes: 2900000},
			2833, 0, 0, 3399600, 0, 3399600},
		{"disk kilobytes held for zero months", Job{Name: "c", RegionBytes: 1024, DiskKilobytes: 9999, DiskMonths: 0},
			1, 0, 0, 1200, 0, 1200},
		{"all-zero rateable work still pays for its region", Job{Name: "c", RegionBytes: 1},
			1, 0, 0, 1200, 0, 1200},
	} {
		got := only(t, scenario(c.j))
		if got.RegionKilobytes != c.kilobytes || got.CPUCharge != c.cpu || got.IOCharge != c.io || got.RegionCharge != c.region || got.DiskCharge != c.disk || got.Total != c.total {
			t.Fatalf("%s: %+v", c.name, got)
		}
		if got.CPUCharge+got.IOCharge+got.RegionCharge+got.DiskCharge != got.Total {
			t.Fatalf("%s: components do not sum to the job total", c.name)
		}
	}
}

func TestRejectedJobIsAResultChargedNothing(t *testing.T) {
	r, e := plan(scenario(Job{Name: "too big", CPUSeconds: 10, IORequests: 50, RegionBytes: 3000001, PrimeTime: true, DiskKilobytes: 100, DiskMonths: 2}))
	if e != nil {
		t.Fatal("a rejection must be a result, not an error:", e)
	}
	got := r.Jobs[0]
	if got.Decision != rejected || got.Total != 0 || got.CPUCharge != 0 || got.DiskCharge != 0 || r.Total != 0 {
		t.Fatal(got, r.Total)
	}
	if !strings.Contains(got.Reason, "3000000-byte ceiling") {
		t.Fatal("missing reason", got.Reason)
	}
}

func TestTotalsCountsAndShares(t *testing.T) {
	r, e := plan(scenario(
		Job{Name: "a", CPUSeconds: 4, IORequests: 120, RegionBytes: 131072, PrimeTime: true},
		Job{Name: "b", CPUSeconds: 2, IORequests: 40, RegionBytes: 262144, DiskKilobytes: 512, DiskMonths: 3},
		Job{Name: "c", CPUSeconds: 1, IORequests: 1, RegionBytes: 1048576, PrimeTime: true},
		Job{Name: "d", CPUSeconds: 1, IORequests: 1, RegionBytes: 3000001},
	))
	if e != nil {
		t.Fatal(e)
	}
	if r.Admitted != 2 || r.Deferred != 1 || r.Rejected != 1 {
		t.Fatal(r.Admitted, r.Deferred, r.Rejected)
	}
	want := Money(1189600 + 8499200 + (250000 + 300 + 1024*1200))
	if r.Total != want {
		t.Fatal(r.Total, want)
	}
	var sum, bp Money
	for _, c := range r.Components {
		sum += c.Charge
		bp += Money(c.ShareBasisPoints)
	}
	if sum != r.Total {
		t.Fatal("component charges must sum to the total", sum, r.Total)
	}
	if len(r.Components) != 4 || bp > 10000 || bp < 10000-4 {
		t.Fatal("truncated shares drifted", bp)
	}
	if r.Components[0].Charge != 1000000+500000+250000 || r.Components[3].Charge != 7680000 {
		t.Fatal(r.Components)
	}
	if r.Components[0].Percent() != "15.66%" {
		t.Fatal(r.Components[0].Percent())
	}
	if (Money(1189600)).String() != "$11.89600" {
		t.Fatal("money formatting")
	}
}

func TestEmptyReportHasNoInventedShares(t *testing.T) {
	r, e := plan(scenario(Job{Name: "too big", RegionBytes: 3000001}))
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range r.Components {
		if c.ShareBasisPoints != 0 || c.Charge != 0 {
			t.Fatal("share of a zero total", c)
		}
	}
}

func TestRejections(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*Scenario)
	}{
		{"no jobs", func(s *Scenario) { s.Jobs = nil }},
		{"more than 100 jobs", func(s *Scenario) {
			s.Jobs = make([]Job, 101)
			for i := range s.Jobs {
				s.Jobs[i] = job(1024, false)
			}
		}},
		{"empty job name", func(s *Scenario) { s.Jobs[0].Name = "" }},
		{"blank job name", func(s *Scenario) { s.Jobs[0].Name = "   " }},
		{"untrimmed job name", func(s *Scenario) { s.Jobs[0].Name = " case" }},
		{"overlong job name", func(s *Scenario) { s.Jobs[0].Name = strings.Repeat("x", 101) }},
		{"negative CPU seconds", func(s *Scenario) { s.Jobs[0].CPUSeconds = -1 }},
		{"CPU seconds over the bound", func(s *Scenario) { s.Jobs[0].CPUSeconds = maxCPUSeconds + 1 }},
		{"negative I/O count", func(s *Scenario) { s.Jobs[0].IORequests = -1 }},
		{"I/O count over the bound", func(s *Scenario) { s.Jobs[0].IORequests = maxIORequests + 1 }},
		{"zero region size", func(s *Scenario) { s.Jobs[0].RegionBytes = 0 }},
		{"negative region size", func(s *Scenario) { s.Jobs[0].RegionBytes = -1 }},
		{"region size over the bound", func(s *Scenario) { s.Jobs[0].RegionBytes = maxRegionBytes + 1 }},
		{"negative disk kilobytes", func(s *Scenario) { s.Jobs[0].DiskKilobytes = -1 }},
		{"disk kilobytes over the bound", func(s *Scenario) { s.Jobs[0].DiskKilobytes = maxDiskKilobytes + 1 }},
		{"negative disk months", func(s *Scenario) { s.Jobs[0].DiskMonths = -1 }},
		{"disk months over the bound", func(s *Scenario) { s.Jobs[0].DiskMonths = maxDiskMonths + 1 }},
		{"negative CPU rate", func(s *Scenario) { s.Rates.CPUSecond = -1 }},
		{"negative I/O rate", func(s *Scenario) { s.Rates.IORequest = -1 }},
		{"negative region rate", func(s *Scenario) { s.Rates.RegionKB = -1 }},
		{"negative disk rate", func(s *Scenario) { s.Rates.DiskKBMonth = -1 }},
		{"rate over the bound", func(s *Scenario) { s.Rates.CPUSecond = maxRate + 1 }},
		{"overlong rate note", func(s *Scenario) { s.Rates.Note = strings.Repeat("x", 301) }},
		{"missing rate schedule", func(s *Scenario) { s.Rates = nil }},
		{"prime-time threshold above the ceiling", func(s *Scenario) { s.PrimeRegionBytes = s.RegionCeilingBytes + 1 }},
		{"negative prime-time threshold", func(s *Scenario) { s.PrimeRegionBytes = -1 }},
		{"zero ceiling", func(s *Scenario) { s.PrimeRegionBytes, s.RegionCeilingBytes = 0, 0 }},
		{"negative ceiling", func(s *Scenario) { s.PrimeRegionBytes, s.RegionCeilingBytes = 0, -1 }},
		{"ceiling over the bound", func(s *Scenario) { s.RegionCeilingBytes = maxRegionBytes + 1 }},
	} {
		s := scenario(job(1024, true))
		c.change(&s)
		if _, e := plan(s); e == nil {
			t.Fatalf("accepted %s", c.name)
		}
	}
	s := scenario()
	for i := 0; i < maxJobs; i++ {
		s.Jobs = append(s.Jobs, job(1024, true))
	}
	if r, e := plan(s); e != nil || len(r.Jobs) != maxJobs {
		t.Fatal("rejected the maximum valid job count", e)
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, e := os.ReadFile("jobs.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Jobs) != 6 {
		t.Fatal(e, len(r.Jobs))
	}
	if r.Admitted != 4 || r.Deferred != 1 || r.Rejected != 1 || r.Total != 494160200 {
		t.Fatal(r.Admitted, r.Deferred, r.Rejected, r.Total)
	}
	if !strings.Contains(r.Rates.Note, "NOT CCN's 1971 PRICES") {
		t.Fatal("sample schedule must be labelled illustrative")
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	for _, want := range []string{"illustrative placeholders, not CCN's 1971 prices", "$4941.60200", "deferred out of prime time", "rejected above the ceiling", "rfc-0024-memo-register"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal("missing from HTML:", want)
		}
	}
	for _, v := range []string{"null", string(data) + "{}", `{"unknown":1}`, strings.Repeat(" ", 65537),
		strings.Replace(string(data), `"region_bytes": 131072`, `"region_bytes": -1`, 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	s := scenario(job(1024, true))
	s.Jobs[0].Name = "<script>alert(1)</script>"
	raw, _ := json.Marshal(s)
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", e)
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if e = run(args, bytes.NewReader(data), failWriter{}); e == nil {
			t.Fatal("lost output error")
		}
	}
	if e = run([]string{"unexpected"}, bytes.NewReader(data), &out); e == nil {
		t.Fatal("unexpected argument accepted")
	}
}
