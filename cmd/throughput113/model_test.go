package main

import (
	"reflect"
	"strings"
	"testing"
)

// base is RFC 113's own measurement: 250 80-character cards a minute, each
// card its own message, against the advertised 30 kilobit rate.
func base() Scenario {
	return Scenario{
		Name: "case", CardRate: 250, CardSize: 80, BitsPerChar: 8,
		AdvertisedRate: 30000, OverheadBits: 96, Factors: []int64{1},
		Jobs: 100, MessagesPerJob: 2800,
		Failures: []Failure{{Kind: kindLostRFNM, CardOrdinal: 1}},
	}
}

func rep(t *testing.T, s Scenario) Report {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRFCMeasuredRateAndShareOfAdvertised(t *testing.T) {
	r := rep(t, base())
	// 250 * 80 * 8 / 60 = 2666.666... bit/s, carried as milli-bit/s.
	if r.MeasuredMil != 2666667 || r.MeasuredRateText() != "2666.667" {
		t.Fatalf("measured rate %d (%s), want 2666667 (2666.667)", r.MeasuredMil, r.MeasuredRateText())
	}
	// 2666.667 / 30000 = 8.889 per cent, carried as milli-per-cent.
	if r.MeasuredPctMil != 8889 || r.MeasuredPercentText() != "8.889" {
		t.Fatalf("measured share %d (%s), want 8889 (8.889)", r.MeasuredPctMil, r.MeasuredPercentText())
	}
	if r.BitsPerCard != 640 {
		t.Fatalf("bits per card %d, want 640", r.BitsPerCard)
	}
}

func TestBlockingFactorOneReproducesTheUnblockedRate(t *testing.T) {
	for _, overhead := range []int64{0, 96, 1000} {
		s := base()
		s.OverheadBits = overhead
		r := rep(t, s)
		b := r.Blocking[0]
		if b.Factor != 1 || b.AchievedMil != r.MeasuredMil || b.PercentMil != r.MeasuredPctMil {
			t.Fatalf("overhead %d: factor 1 gave %d/%d, want the measured %d/%d", overhead, b.AchievedMil, b.PercentMil, r.MeasuredMil, r.MeasuredPctMil)
		}
		if b.LineBound {
			t.Fatalf("overhead %d: factor 1 should be bound by per-message cost, not the line", overhead)
		}
		if b.BitsPerMsg != overhead+640 {
			t.Fatalf("overhead %d: message bits %d, want %d", overhead, b.BitsPerMsg, overhead+640)
		}
	}
}

func TestBlockingGainIsMonotonic(t *testing.T) {
	s := base()
	s.Factors = nil
	for f := int64(1); f <= maxBlockingFactors; f++ {
		s.Factors = append(s.Factors, f)
	}
	r := rep(t, s)
	if len(r.Blocking) != maxBlockingFactors {
		t.Fatalf("got %d rows, want %d", len(r.Blocking), maxBlockingFactors)
	}
	for i := 1; i < len(r.Blocking); i++ {
		if r.Blocking[i].AchievedMil < r.Blocking[i-1].AchievedMil {
			t.Fatalf("factor %d achieved %d, less than factor %d at %d", r.Blocking[i].Factor, r.Blocking[i].AchievedMil, r.Blocking[i-1].Factor, r.Blocking[i-1].AchievedMil)
		}
	}
	// Blocking two cards into one message doubles the card rate while the
	// per-message cost still binds.
	if r.Blocking[1].AchievedMil != 5333333 {
		t.Fatalf("factor 2 achieved %d, want 5333333", r.Blocking[1].AchievedMil)
	}
}

func TestAdvertisedRateReachedOnlyWithoutOverhead(t *testing.T) {
	s := base()
	s.OverheadBits = 0
	s.Factors = []int64{11, 12}
	r := rep(t, s)
	// 250 cards/min * 640 bits * 12 = 32000 bit/s offered, capped by the line.
	if !r.Reached || r.ReachedAt != 12 {
		t.Fatalf("no overhead: reached=%v at %d, want true at 12", r.Reached, r.ReachedAt)
	}
	if r.Blocking[0].AchievedMil != 29333333 || r.Blocking[1].AchievedMil != 30000000 {
		t.Fatalf("no overhead: factors 11/12 achieved %d/%d, want 29333333/30000000", r.Blocking[0].AchievedMil, r.Blocking[1].AchievedMil)
	}
	if r.Blocking[1].PercentMil != 100000 || !r.Blocking[1].LineBound {
		t.Fatalf("no overhead: factor 12 share %d, line bound %v, want 100000 and true", r.Blocking[1].PercentMil, r.Blocking[1].LineBound)
	}

	// Any positive overhead spends part of every message on something other
	// than card images, so the card bit rate never equals the line rate.
	for _, overhead := range []int64{1, 96, maxOverheadBits} {
		s.OverheadBits = overhead
		s.Factors = []int64{maxFactor}
		r := rep(t, s)
		if r.Reached || r.ReachedAt != 0 {
			t.Fatalf("overhead %d: reached=%v at %d, want false at 0", overhead, r.Reached, r.ReachedAt)
		}
		if r.Blocking[0].AchievedMil >= 30000000 {
			t.Fatalf("overhead %d: factor %d achieved %d, which is not below the line rate", overhead, maxFactor, r.Blocking[0].AchievedMil)
		}
	}
}

func TestFailureRegister(t *testing.T) {
	rfc := []Failure{
		{Kind: kindLostRFNM, CardOrdinal: 1},
		{Kind: kindLostRFNM, CardOrdinal: 1},
		{Kind: kindGarbled, CardOrdinal: 2},
		{Kind: kindGarbled, CardOrdinal: 2},
		{Kind: kindGarbled, CardOrdinal: 2},
	}
	spread := []Failure{
		{Kind: kindGarbled, CardOrdinal: 2},
		{Kind: kindGarbled, CardOrdinal: 3},
		{Kind: kindGarbled, CardOrdinal: 7},
	}
	cases := []struct {
		name            string
		jobs, perJob    int64
		failures        []Failure
		want            Register
		wantNoOrdinalAt bool
	}{
		{
			name: "RFC 113's own five failures over more than 100 jobs",
			jobs: 100, perJob: 2800, failures: rfc,
			want: Register{Jobs: 100, Messages: 280000, Failures: 5, LostRFNM: 2, Garbled: 3,
				SilentRFNMLoss: 2, PerMillionJobs: 50000, PerMillionMessages: 18,
				GarbledOrdinals: []int64{2}, Systematic: true, ConcentratedAt: 2},
		},
		{
			name: "three garblings on three ordinals are not a concentration",
			jobs: 10, perJob: 100, failures: spread,
			want: Register{Jobs: 10, Messages: 1000, Failures: 3, Garbled: 3,
				PerMillionJobs: 300000, PerMillionMessages: 3000,
				GarbledOrdinals: []int64{2, 3, 7}},
			wantNoOrdinalAt: true,
		},
		{
			name: "a type 9 message with the RFNM loss is not a silent loss",
			jobs: 4, perJob: 25, failures: []Failure{{Kind: kindLostRFNM, CardOrdinal: 1, Type9Reported: true}},
			want: Register{Jobs: 4, Messages: 100, Failures: 1, LostRFNM: 1,
				PerMillionJobs: 250000, PerMillionMessages: 10000, GarbledOrdinals: []int64{}},
			wantNoOrdinalAt: true,
		},
		{
			name: "one garbling alone is a sample, not a pattern",
			jobs: 2, perJob: 50, failures: []Failure{{Kind: kindGarbled, CardOrdinal: 2}, {Kind: kindOther, CardOrdinal: 9}},
			want: Register{Jobs: 2, Messages: 100, Failures: 2, Garbled: 1, Other: 1,
				PerMillionJobs: 1000000, PerMillionMessages: 20000, GarbledOrdinals: []int64{2}},
			wantNoOrdinalAt: true,
		},
		{
			name: "a clean run",
			jobs: 100, perJob: 2800, failures: nil,
			want:            Register{Jobs: 100, Messages: 280000, GarbledOrdinals: []int64{}},
			wantNoOrdinalAt: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := base()
			s.Jobs, s.MessagesPerJob, s.Failures = c.jobs, c.perJob, c.failures
			got := rep(t, s).Register
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("register %+v, want %+v", got, c.want)
			}
			if c.wantNoOrdinalAt && got.ConcentratedAt != 0 {
				t.Fatalf("reported a concentration ordinal %d without a concentration", got.ConcentratedAt)
			}
		})
	}
}

func TestRejections(t *testing.T) {
	cases := []struct {
		name  string
		mut   func(*Scenario)
		match string
	}{
		{"no name", func(s *Scenario) { s.Name = "  " }, "no name"},
		{"zero card rate", func(s *Scenario) { s.CardRate = 0 }, "card rate"},
		{"negative card rate", func(s *Scenario) { s.CardRate = -250 }, "card rate"},
		{"card rate over the bound", func(s *Scenario) { s.CardRate = maxCardRate + 1 }, "card rate"},
		{"zero card size", func(s *Scenario) { s.CardSize = 0 }, "card size"},
		{"negative card size", func(s *Scenario) { s.CardSize = -80 }, "card size"},
		{"zero bits per character", func(s *Scenario) { s.BitsPerChar = 0 }, "bits per character"},
		{"negative bits per character", func(s *Scenario) { s.BitsPerChar = -8 }, "bits per character"},
		{"zero advertised rate", func(s *Scenario) { s.AdvertisedRate = 0 }, "advertised rate"},
		{"negative advertised rate", func(s *Scenario) { s.AdvertisedRate = -30000 }, "advertised rate"},
		{"no blocking factors", func(s *Scenario) { s.Factors = nil }, "no blocking factors"},
		{"empty blocking factors", func(s *Scenario) { s.Factors = []int64{} }, "no blocking factors"},
		{"blocking factor below one", func(s *Scenario) { s.Factors = []int64{1, 0, 4} }, "blocking factor 0"},
		{"negative blocking factor", func(s *Scenario) { s.Factors = []int64{-2} }, "blocking factor -2"},
		{"too many blocking factors", func(s *Scenario) {
			s.Factors = make([]int64, maxBlockingFactors+1)
			for i := range s.Factors {
				s.Factors[i] = 1
			}
		}, "at most 50"},
		{"negative overhead", func(s *Scenario) { s.OverheadBits = -1 }, "per-message overhead"},
		{"no jobs", func(s *Scenario) { s.Jobs = 0 }, "job count"},
		{"negative jobs", func(s *Scenario) { s.Jobs = -100 }, "job count"},
		{"no messages per job", func(s *Scenario) { s.MessagesPerJob = 0 }, "messages per job"},
		{"more failures than messages", func(s *Scenario) {
			s.Jobs, s.MessagesPerJob = 1, 1
			s.Failures = []Failure{{Kind: kindGarbled, CardOrdinal: 2}, {Kind: kindGarbled, CardOrdinal: 2}}
		}, "exceed the 1 messages"},
		{"unknown failure kind", func(s *Scenario) {
			s.Failures = []Failure{{Kind: "cosmic_ray", CardOrdinal: 2}}
		}, `kind "cosmic_ray"`},
		{"empty failure kind", func(s *Scenario) {
			s.Failures = []Failure{{CardOrdinal: 2}}
		}, `kind ""`},
		{"card ordinal below one", func(s *Scenario) {
			s.Failures = []Failure{{Kind: kindGarbled, CardOrdinal: 0}}
		}, "card ordinal 0"},
		{"negative card ordinal", func(s *Scenario) {
			s.Failures = []Failure{{Kind: kindGarbled, CardOrdinal: -2}}
		}, "card ordinal -2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := base()
			c.mut(&s)
			r, err := plan(s)
			if err == nil {
				t.Fatalf("accepted invalid input, reporting %+v", r)
			}
			if !strings.Contains(err.Error(), c.match) {
				t.Fatalf("error %q does not mention %q", err, c.match)
			}
		})
	}
}

// A rate far below the advertised one and a systematic ordinal concentration
// are findings, not errors: RFC 113's own scenario reports both and succeeds.
func TestFindingsAreNotErrors(t *testing.T) {
	s := base()
	s.Failures = []Failure{{Kind: kindGarbled, CardOrdinal: 2}, {Kind: kindGarbled, CardOrdinal: 2}}
	r := rep(t, s)
	if r.MeasuredPctMil >= 100000 || !r.Register.Systematic || r.Register.ConcentratedAt != 2 {
		t.Fatalf("expected a low rate and a concentration at ordinal 2, got %+v", r)
	}
}
