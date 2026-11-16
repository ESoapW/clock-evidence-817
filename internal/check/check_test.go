package check

import (
	"os"
	"path/filepath"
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
