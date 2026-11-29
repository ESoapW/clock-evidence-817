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
