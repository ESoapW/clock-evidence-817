package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"clock-evidence-817/internal/chrony"
	"clock-evidence-817/internal/policy"
)

func load(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return string(b)
}

func runFixture(t *testing.T, base string, pol *policy.Policy) []Finding {
	t.Helper()
	tr := chrony.ParseTracking(load(t, base+".tracking.txt"))
	srcs := chrony.ParseSources(load(t, base+".sources.txt"))
	return Run(tr, srcs, pol, Options{MaxRootDispersion: 1.0, MaxSystemOffset: 1.0})
}

func corpPolicy(t *testing.T) *policy.Policy {
	t.Helper()
	p, err := policy.Load(load(t, "policy.txt"))
	if err != nil {
		t.Fatal(err)
	}
	return &p
}

func findByCheck(fs []Finding, name string) []Finding {
	var out []Finding
	for _, f := range fs {
		if f.Check == name {
			out = append(out, f)
		}
	}
	return out
}

func TestHealthyHasNoGaps(t *testing.T) {
	fs := runFixture(t, "healthy", corpPolicy(t))
	if n := Gaps(fs); n != 0 {
		t.Errorf("healthy host: %d gaps, want 0; findings: %+v", n, fs)
	}
}

func TestUnsyncedHasExpectedGaps(t *testing.T) {
	fs := runFixture(t, "unsynced", corpPolicy(t))
	for _, name := range []string{
		"Clock synchronised (stratum)",
		"Leap status normal",
		"Root dispersion within local threshold",
		"A time source is selected",
	} {
		got := findByCheck(fs, name)
		if len(got) != 1 || got[0].Result != Gap {
			t.Errorf("check %q: got %+v, want one GAP", name, got)
		}
	}
	if got := findByCheck(fs, "Time sources reachable"); len(got) != 2 {
		t.Errorf("reachability: got %d findings, want 2 (one per dead source)", len(got))
	}
	if got := findByCheck(fs, "Selected source is an approved source"); len(got) != 1 || got[0].Result != NotChecked {
		t.Errorf("approved-source check with nothing selected: got %+v, want NOT CHECKED", got)
	}
}

func TestUnapprovedSourceIsTheOnlyGap(t *testing.T) {
	fs := runFixture(t, "unapproved", corpPolicy(t))
	if n := Gaps(fs); n != 1 {
		t.Fatalf("unapproved host: %d gaps, want exactly 1; findings: %+v", n, fs)
	}
	got := findByCheck(fs, "Selected source is an approved source")
	if len(got) != 1 || got[0].Result != Gap {
		t.Errorf("the single gap should be the approved-source check, got %+v", got)
	}
}

func TestNoPolicyIsAGap(t *testing.T) {
	fs := runFixture(t, "healthy", nil)
	got := findByCheck(fs, "Selected source is an approved source")
	if len(got) != 1 || got[0].Result != Gap {
		t.Errorf("running without a policy must surface as a GAP, got %+v", got)
	}
}

func TestUnparseableReachIsAGapNotAReachZeroClaim(t *testing.T) {
	// A selected, approved source whose Reach column is unreadable
	// ("---") must not be reported as "Reach 0: none of the last 8
	// polls succeeded": that claim was fabricated from a failed octal
	// parse. The reachability finding must say the value is unreadable,
	// and the selected/approved checks must still pass, so the only gap
	// is the unreadable Reach.
	tr := chrony.ParseTracking(load(t, "healthy.tracking.txt"))
	srcs := chrony.ParseSources("MS Name/IP address  Stratum Poll Reach LastRx Last sample\n" +
		"^* ntp1.corp.example.com         1   6   ---    23   +123us[ +234us] +/-  567us\n" +
		"^+ ntp2.corp.example.com         1   6   377    45   -234us[ -123us] +/-  678us\n")
	fs := Run(tr, srcs, corpPolicy(t), Options{MaxRootDispersion: 1.0, MaxSystemOffset: 1.0})
	if n := Gaps(fs); n != 1 {
		t.Fatalf("unreadable Reach: %d gaps, want exactly 1; findings: %+v", n, fs)
	}
	got := findByCheck(fs, "Time sources reachable")
	if len(got) != 1 || got[0].Result != Gap {
		t.Fatalf("reachability: got %+v, want one GAP", got)
	}
	if !strings.Contains(got[0].Note, "unreadable Reach value") {
		t.Errorf("reachability note = %q, want it to say the Reach value is unreadable", got[0].Note)
	}
	if strings.Contains(got[0].Note, "none of the last 8 polls succeeded") {
		t.Errorf("reachability note still makes the Reach 0 claim: %q", got[0].Note)
	}
}

func TestNonFiniteDispersionIsAGapNotAPass(t *testing.T) {
	// A capture whose Root dispersion is "nan" must not pass the
	// threshold check: NaN compares false against every threshold,
	// so the pre-fix code reported a PASS with "NaN s" as evidence.
	// The dispersion check must be a GAP, and it must be the only one.
	tr := chrony.ParseTracking("Reference ID    : C0A80101 (ntp1.corp.example.com)\n" +
		"Stratum         : 2\n" +
		"System time     : 0.000123456 seconds fast of NTP time\n" +
		"Root delay      : 0.001234567 seconds\n" +
		"Root dispersion : nan seconds\n" +
		"Leap status     : Normal\n")
	srcs := chrony.ParseSources(load(t, "healthy.sources.txt"))
	fs := Run(tr, srcs, corpPolicy(t), Options{MaxRootDispersion: 1.0, MaxSystemOffset: 1.0})
	if n := Gaps(fs); n != 1 {
		t.Fatalf("nan dispersion: %d gaps, want exactly 1; findings: %+v", n, fs)
	}
	got := findByCheck(fs, "Root dispersion within local threshold")
	if len(got) != 1 || got[0].Result != Gap {
		t.Errorf("dispersion check with nan value: got %+v, want one GAP", got)
	}
	if strings.Contains(got[0].Note, "NaN") {
		t.Errorf("dispersion note still quotes the NaN value: %q", got[0].Note)
	}
}

func TestNonFiniteOffsetIsAGapNotAPass(t *testing.T) {
	// Same class as the dispersion case: a "nan" System time offset
	// must be a GAP, not a PASS with a NaN magnitude.
	tr := chrony.ParseTracking("Reference ID    : C0A80101 (ntp1.corp.example.com)\n" +
		"Stratum         : 2\n" +
		"System time     : nan seconds fast of NTP time\n" +
		"Root delay      : 0.001234567 seconds\n" +
		"Root dispersion : 0.002345678 seconds\n" +
		"Leap status     : Normal\n")
	srcs := chrony.ParseSources(load(t, "healthy.sources.txt"))
	fs := Run(tr, srcs, corpPolicy(t), Options{MaxRootDispersion: 1.0, MaxSystemOffset: 1.0})
	if n := Gaps(fs); n != 1 {
		t.Fatalf("nan offset: %d gaps, want exactly 1; findings: %+v", n, fs)
	}
	got := findByCheck(fs, "System time offset magnitude")
	if len(got) != 1 || got[0].Result != Gap {
		t.Errorf("offset check with nan value: got %+v, want one GAP", got)
	}
}

func TestUnparseableFieldsSayPresentNotMissing(t *testing.T) {
	// All three numeric tracking fields present but unreadable
	// ("?" stratum, "nan" offset, "n/a" dispersion): each finding
	// must be a GAP quoting the actual line and saying the value
	// could not be read, never "no <field> found in tracking output".
	// The stratum finding must not be the "Stratum 16" unsync note.
	tr := chrony.ParseTracking("Reference ID    : C0A80101 (ntp1.corp.example.com)\n" +
		"Stratum         : ?\n" +
		"System time     : nan seconds fast of NTP time\n" +
		"Root delay      : 0.001234567 seconds\n" +
		"Root dispersion : n/a seconds\n" +
		"Leap status     : Normal\n")
	srcs := chrony.ParseSources(load(t, "healthy.sources.txt"))
	fs := Run(tr, srcs, corpPolicy(t), Options{MaxRootDispersion: 1.0, MaxSystemOffset: 1.0})
	if n := Gaps(fs); n != 3 {
		t.Fatalf("unparseable fields: %d gaps, want exactly 3; findings: %+v", n, fs)
	}
	for _, want := range []struct {
		check   string
		rawLine string
	}{
		{"Clock synchronised (stratum)", "Stratum         : ?"},
		{"Root dispersion within local threshold", "Root dispersion : n/a seconds"},
		{"System time offset magnitude", "System time     : nan seconds fast of NTP time"},
	} {
		got := findByCheck(fs, want.check)
		if len(got) != 1 || got[0].Result != Gap {
			t.Errorf("check %q: got %+v, want one GAP", want.check, got)
			continue
		}
		if !strings.Contains(got[0].Evidence, want.rawLine) {
			t.Errorf("check %q: evidence = %q, want it to quote the line %q", want.check, got[0].Evidence, want.rawLine)
		}
		if strings.Contains(got[0].Evidence, "no ") && strings.Contains(got[0].Evidence, "field found") {
			t.Errorf("check %q: evidence still claims the field is missing: %q", want.check, got[0].Evidence)
		}
		if !strings.Contains(got[0].Note, "could not be read as a number") {
			t.Errorf("check %q: note = %q, want it to say the value could not be read", want.check, got[0].Note)
		}
	}
	if got := findByCheck(fs, "Clock synchronised (stratum)"); len(got) == 1 && strings.Contains(got[0].Note, "Stratum 16") {
		t.Errorf("stratum finding uses the unsync note for an unreadable value: %q", got[0].Note)
	}
}

func TestMissingFieldsStillSayNotFound(t *testing.T) {
	// The mirror case: with the three numeric lines genuinely absent,
	// the findings must keep the "no <field> found" wording, so the
	// missing/unreadable distinction is pinned on both sides.
	tr := chrony.ParseTracking("")
	fs := Run(tr, nil, corpPolicy(t), Options{MaxRootDispersion: 1.0, MaxSystemOffset: 1.0})
	if n := Gaps(fs); n != 6 {
		t.Fatalf("missing fields, no sources: %d gaps, want 6; findings: %+v", n, fs)
	}
	for _, want := range []struct {
		check    string
		evidence string
	}{
		{"Clock synchronised (stratum)", "no Stratum field found in tracking output"},
		{"Root dispersion within local threshold", "no Root dispersion field found in tracking output"},
		{"System time offset magnitude", "no System time field found in tracking output"},
	} {
		got := findByCheck(fs, want.check)
		if len(got) != 1 || got[0].Result != Gap || got[0].Evidence != want.evidence {
			t.Errorf("check %q: got %+v, want one GAP with evidence %q", want.check, got, want.evidence)
		}
	}
}

func TestNoSourcesStillReportsSelectedCheck(t *testing.T) {
	// With no source lines at all, the "A time source is selected"
	// finding used to vanish from the report entirely: no branch of
	// the check-6 switch matched, so the report had 6 findings and
	// the selected-source question went unanswered. It must be a GAP,
	// and the approved-source check stays NOT CHECKED.
	tr := chrony.ParseTracking(load(t, "healthy.tracking.txt"))
	fs := Run(tr, nil, corpPolicy(t), Options{MaxRootDispersion: 1.0, MaxSystemOffset: 1.0})
	if n := Gaps(fs); n != 2 {
		t.Fatalf("no sources: %d gaps, want 2 (reachability + selected); findings: %+v", n, fs)
	}
	if len(fs) != 7 {
		t.Errorf("no sources: %d findings, want 7 (one per check)", len(fs))
	}
	got := findByCheck(fs, "A time source is selected")
	if len(got) != 1 || got[0].Result != Gap {
		t.Errorf("selected-source check with no sources: got %+v, want one GAP", got)
	}
	if got := findByCheck(fs, "Time sources reachable"); len(got) != 1 || got[0].Result != Gap {
		t.Errorf("reachability with no sources: got %+v, want one GAP", got)
	}
	if got := findByCheck(fs, "Selected source is an approved source"); len(got) != 1 || got[0].Result != NotChecked {
		t.Errorf("approved-source check with no sources: got %+v, want NOT CHECKED", got)
	}
}

func TestNoSourcesWithoutPolicy(t *testing.T) {
	// Same empty-sources case, but run without a policy: the
	// approved-source check is its own GAP (no policy supplied) while
	// the selected-source check stays a GAP, not a silent omission.
	tr := chrony.ParseTracking(load(t, "healthy.tracking.txt"))
	fs := Run(tr, []chrony.Source{}, nil, Options{MaxRootDispersion: 1.0, MaxSystemOffset: 1.0})
	if n := Gaps(fs); n != 3 {
		t.Fatalf("no sources, no policy: %d gaps, want 3; findings: %+v", n, fs)
	}
	got := findByCheck(fs, "A time source is selected")
	if len(got) != 1 || got[0].Result != Gap {
		t.Errorf("selected-source check with no sources: got %+v, want one GAP", got)
	}
	got = findByCheck(fs, "Selected source is an approved source")
	if len(got) != 1 || got[0].Result != Gap {
		t.Errorf("approved-source check without a policy: got %+v, want one GAP", got)
	}
}

func TestGenuineReachZeroStillClaimsReachZero(t *testing.T) {
	// The mirror case: a source whose Reach column really reads 0 must
	// keep the existing "Reach 0" wording, so the fix does not blunt
	// the genuine unreachable-source finding.
	fs := runFixture(t, "unsynced", corpPolicy(t))
	got := findByCheck(fs, "Time sources reachable")
	if len(got) != 2 {
		t.Fatalf("reachability: got %d findings, want 2", len(got))
	}
	for _, f := range got {
		if !strings.Contains(f.Note, "Reach 0: none of the last 8 polls succeeded") {
			t.Errorf("genuine Reach 0 finding lost its wording: %+v", f)
		}
	}
}
