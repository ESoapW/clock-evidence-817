package chrony

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return string(b)
}

func TestParseTrackingHealthy(t *testing.T) {
	tr := ParseTracking(fixture(t, "healthy.tracking.txt"))
	if tr.Stratum != 2 || !tr.StratumSeen {
		t.Errorf("stratum = %d (seen %v), want 2/true", tr.Stratum, tr.StratumSeen)
	}
	if tr.ReferenceName != "ntp1.corp.example.com" {
		t.Errorf("reference name = %q", tr.ReferenceName)
	}
	if math.Abs(tr.SystemOffset-0.000123456) > 1e-12 {
		t.Errorf("offset = %v, want +0.000123456 (fast)", tr.SystemOffset)
	}
	if math.Abs(tr.RootDispersion-0.002345678) > 1e-12 {
		t.Errorf("dispersion = %v", tr.RootDispersion)
	}
	if tr.LeapStatus != "Normal" {
		t.Errorf("leap = %q", tr.LeapStatus)
	}
}

func TestParseTrackingSlowIsNegative(t *testing.T) {
	tr := ParseTracking(fixture(t, "unapproved.tracking.txt"))
	if tr.SystemOffset >= 0 {
		t.Errorf("offset = %v, want negative (slow)", tr.SystemOffset)
	}
}

func TestParseTrackingUnsynced(t *testing.T) {
	tr := ParseTracking(fixture(t, "unsynced.tracking.txt"))
	if tr.Stratum != 16 {
		t.Errorf("stratum = %d, want 16", tr.Stratum)
	}
	if tr.LeapStatus != "Not synchronised" {
		t.Errorf("leap = %q", tr.LeapStatus)
	}
}

func TestParseSourcesHealthy(t *testing.T) {
	srcs := ParseSources(fixture(t, "healthy.sources.txt"))
	if len(srcs) != 2 {
		t.Fatalf("got %d sources, want 2", len(srcs))
	}
	if !srcs[0].Selected() || srcs[0].Name != "ntp1.corp.example.com" {
		t.Errorf("source 0 = %+v", srcs[0])
	}
	if srcs[0].Reach != 0o377 {
		t.Errorf("reach = %d, want octal 377 (%d)", srcs[0].Reach, 0o377)
	}
}

func TestParseSourcesUnsyncedReachZero(t *testing.T) {
	srcs := ParseSources(fixture(t, "unsynced.sources.txt"))
	if len(srcs) != 2 {
		t.Fatalf("got %d sources, want 2", len(srcs))
	}
	for _, s := range srcs {
		if s.Reach != 0 {
			t.Errorf("source %s reach = %d, want 0", s.Name, s.Reach)
		}
		if s.Selected() {
			t.Errorf("source %s unexpectedly selected", s.Name)
		}
	}
}

func TestParseSourcesIgnoresHeaders(t *testing.T) {
	srcs := ParseSources("MS Name/IP address  Stratum Poll Reach LastRx Last sample\n=====\n")
	if len(srcs) != 0 {
		t.Errorf("headers parsed as %d sources", len(srcs))
	}
}
