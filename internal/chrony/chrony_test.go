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

func TestParseTrackingRootDelayPresent(t *testing.T) {
	tr := ParseTracking(fixture(t, "healthy.tracking.txt"))
	if !tr.RootDelayOK {
		t.Errorf("RootDelayOK = false, want true")
	}
	if math.Abs(tr.RootDelay-0.001234567) > 1e-12 {
		t.Errorf("RootDelay = %v, want 0.001234567", tr.RootDelay)
	}
}

func TestParseTrackingRootDelayMissingIsNotZero(t *testing.T) {
	// A capture with Root dispersion but no Root delay line must not be
	// reported as a 0.000000 s delay: the field is simply absent.
	tr := ParseTracking("Stratum         : 2\n" +
		"Root dispersion : 0.002345678 seconds\n" +
		"Leap status     : Normal\n")
	if tr.RootDelayOK {
		t.Errorf("RootDelayOK = true with no Root delay line, want false")
	}
	if tr.RootDelay != 0 {
		t.Errorf("RootDelay = %v, want 0 (unset)", tr.RootDelay)
	}
	if !tr.RootDispOK {
		t.Errorf("RootDispOK = false, want true (dispersion is present)")
	}
}

func TestParseTrackingRootDelayUnparseableIsNotZero(t *testing.T) {
	tr := ParseTracking("Root delay      : n/a seconds\n" +
		"Root dispersion : 0.002345678 seconds\n")
	if tr.RootDelayOK {
		t.Errorf("RootDelayOK = true for an unparseable value, want false")
	}
	if tr.RootDelay != 0 {
		t.Errorf("RootDelay = %v, want 0 (unset)", tr.RootDelay)
	}
}

func TestParseTrackingNonFiniteValuesAreNotOK(t *testing.T) {
	// strconv.ParseFloat accepts "nan" and "inf" without error, so a
	// corrupted capture with a non-finite value used to parse as OK:
	// a NaN dispersion passed the threshold check (every comparison
	// with NaN is false, so "NaN > threshold" is false) and the
	// report printed "NaN s" as evidence. A non-finite value must be
	// treated like an unparseable one: the OK flag stays false and
	// the check reports a gap instead of a fabricated pass.
	cases := []struct {
		name string
		text string
		ok   func(Tracking) bool
	}{
		{"nan dispersion", "Root dispersion : nan seconds\n", func(tr Tracking) bool { return tr.RootDispOK }},
		{"+Inf dispersion", "Root dispersion : +Inf seconds\n", func(tr Tracking) bool { return tr.RootDispOK }},
		{"-inf dispersion", "Root dispersion : -inf seconds\n", func(tr Tracking) bool { return tr.RootDispOK }},
		{"nan offset", "System time     : nan seconds fast of NTP time\n", func(tr Tracking) bool { return tr.SystemOffsetOK }},
		{"inf offset", "System time     : inf seconds slow of NTP time\n", func(tr Tracking) bool { return tr.SystemOffsetOK }},
		{"nan root delay", "Root delay      : nan seconds\n", func(tr Tracking) bool { return tr.RootDelayOK }},
		{"Infinity root delay", "Root delay      : Infinity seconds\n", func(tr Tracking) bool { return tr.RootDelayOK }},
	}
	for _, tc := range cases {
		tr := ParseTracking(tc.text)
		if tc.ok(tr) {
			t.Errorf("%s: parsed as OK, want not-OK", tc.name)
		}
	}
}

func TestParseTrackingUnparseableFieldsAreSeenNotOK(t *testing.T) {
	// A field whose line is present but whose value cannot be parsed
	// ("?", "n/a", "nan", an overflowing number) must be recorded as
	// seen-but-not-OK: the checks and the report must say the value
	// could not be read, not claim the field was absent. A genuinely
	// missing line is seen=false; a healthy line is seen=true/OK=true.
	cases := []struct {
		name string
		text string
		seen func(Tracking) bool
		ok   func(Tracking) bool
	}{
		{"question-mark stratum", "Stratum         : ?\n",
			func(tr Tracking) bool { return tr.StratumSeen },
			func(tr Tracking) bool { return tr.StratumOK }},
		{"empty stratum", "Stratum         :\n",
			func(tr Tracking) bool { return tr.StratumSeen },
			func(tr Tracking) bool { return tr.StratumOK }},
		{"nan offset", "System time     : nan seconds fast of NTP time\n",
			func(tr Tracking) bool { return tr.SystemOffsetSeen },
			func(tr Tracking) bool { return tr.SystemOffsetOK }},
		{"n/a dispersion", "Root dispersion : n/a seconds\n",
			func(tr Tracking) bool { return tr.RootDispSeen },
			func(tr Tracking) bool { return tr.RootDispOK }},
		{"overflowing dispersion", "Root dispersion : 1e999 seconds\n",
			func(tr Tracking) bool { return tr.RootDispSeen },
			func(tr Tracking) bool { return tr.RootDispOK }},
	}
	for _, tc := range cases {
		tr := ParseTracking(tc.text)
		if !tc.seen(tr) {
			t.Errorf("%s: seen = false, want true (the line is present)", tc.name)
		}
		if tc.ok(tr) {
			t.Errorf("%s: parsed as OK, want not-OK", tc.name)
		}
	}

	// Genuinely missing lines: nothing seen, nothing OK.
	tr := ParseTracking("")
	if tr.StratumSeen || tr.StratumOK || tr.SystemOffsetSeen || tr.SystemOffsetOK || tr.RootDispSeen || tr.RootDispOK {
		t.Errorf("empty input: seen/OK flags = %+v, want all false", tr)
	}

	// Healthy fixture: every numeric field seen and OK.
	tr = ParseTracking(fixture(t, "healthy.tracking.txt"))
	if !tr.StratumSeen || !tr.StratumOK || !tr.SystemOffsetSeen || !tr.SystemOffsetOK || !tr.RootDispSeen || !tr.RootDispOK {
		t.Errorf("healthy fixture: seen/OK flags = stratum %v/%v, offset %v/%v, dispersion %v/%v, want all true",
			tr.StratumSeen, tr.StratumOK, tr.SystemOffsetSeen, tr.SystemOffsetOK, tr.RootDispSeen, tr.RootDispOK)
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

func TestParseSourcesBareCaretLineDoesNotPanic(t *testing.T) {
	// A sources line whose first field is a bare "^" (no state character,
	// e.g. from a corrupted capture or a hand-edited file) used to panic
	// in ParseSources with an index-out-of-range on f[0][1]. It must be
	// skipped like any other malformed line, and must not take the valid
	// source on the next line down with it.
	srcs := ParseSources("MS Name/IP address  Stratum Poll Reach LastRx Last sample\n" +
		"^  ntp1.corp.example.com         1   6   377    23   +123us[ +234us] +/-  567us\n" +
		"^* ntp2.corp.example.com         1   6   377    45   -234us[ -123us] +/-  678us\n")
	if len(srcs) != 1 {
		t.Fatalf("got %d sources, want 1 (only the well-formed line)", len(srcs))
	}
	if srcs[0].Name != "ntp2.corp.example.com" || !srcs[0].Selected() {
		t.Errorf("surviving source = %+v, want the selected ntp2 line", srcs[0])
	}
}

func TestParseSourcesBareCaretAlone(t *testing.T) {
	srcs := ParseSources("^  ntp1.corp.example.com         1   6   377    23   +123us[ +234us] +/-  567us\n")
	if len(srcs) != 0 {
		t.Errorf("bare-^ line parsed as %d sources, want 0", len(srcs))
	}
}

func TestParseSourcesPeerLinesAreSources(t *testing.T) {
	// chronyc(1) "sources": the M column is '^' server, '=' peer, '#'
	// local reference clock. Peer lines have the same columns and the
	// same selection-state meanings as server lines, so they are
	// sources. A reference-clock line is not: its name is a reference
	// ID (GPS0), not a host. This input mirrors the manual's own
	// example shape (a `#* GPS0` line above `^?`/`^+` server lines)
	// with two peers added; pre-fix, the peers were invisible and a
	// peer-only host got "no source lines found" gaps.
	srcs := ParseSources("MS Name/IP address         Stratum Poll Reach LastRx Last sample\n" +
		"===============================================================================\n" +
		"#* GPS0                          0   4   377    11   -479ns[ -621ns] +/-  134ns\n" +
		"^? foo.example.net               2   6   377    23   -923us[ -924us] +/-  43ms\n" +
		"^+ bar.example.net               1   6   377    21  -2629us[-2619us] +/-  86ms\n" +
		"=* peer1.corp.example.com        2   6   377    30   +100us[ +100us] +/-  500us\n" +
		"=+ peer2.corp.example.com        2   6   377    31   +101us[ +101us] +/-  501us\n")
	if len(srcs) != 4 {
		t.Fatalf("got %d sources, want 4 (2 servers + 2 peers, no reference clock)", len(srcs))
	}
	want := []struct {
		name     string
		state    byte
		selected bool
		reach    int64
	}{
		{"foo.example.net", '?', false, 0o377},
		{"bar.example.net", '+', false, 0o377},
		{"peer1.corp.example.com", '*', true, 0o377},
		{"peer2.corp.example.com", '+', false, 0o377},
	}
	for i, w := range want {
		s := srcs[i]
		if s.Name != w.name || s.State != w.state || s.Selected() != w.selected || s.Reach != w.reach || !s.ReachOK {
			t.Errorf("source %d = %+v, want name %q state %q selected %v reach %o", i, s, w.name, string(w.state), w.selected, w.reach)
		}
	}
	for _, s := range srcs {
		if s.Name == "GPS0" {
			t.Errorf("reference clock GPS0 parsed as a source: %+v", s)
		}
	}
}

func TestParseSourcesReferenceClockAloneIsNoSources(t *testing.T) {
	// A host disciplined to a local reference clock lists only a '#'
	// line; it must still report "no source lines" (the reference
	// clock is not a source this tool can check), not silently count
	// GPS0 as a source.
	srcs := ParseSources("MS Name/IP address         Stratum Poll Reach LastRx Last sample\n" +
		"#* GPS0                          0   4   377    11   -479ns[ -621ns] +/-  134ns\n")
	if len(srcs) != 0 {
		t.Errorf("reference-clock line parsed as %d sources, want 0", len(srcs))
	}
}

func TestParseSourcesBareEqualsLineDoesNotPanic(t *testing.T) {
	// Mirror of the bare-"^" case: a mode/state field that is a bare
	// "=" (no state character) must be skipped, not panic on f[0][1],
	// and must not take the valid peer on the next line down with it.
	srcs := ParseSources("MS Name/IP address  Stratum Poll Reach LastRx Last sample\n" +
		"=  peer1.corp.example.com         2   6   377    30   +100us[ +100us] +/-  500us\n" +
		"=* peer2.corp.example.com         2   6   377    31   +101us[ +101us] +/-  501us\n")
	if len(srcs) != 1 {
		t.Fatalf("got %d sources, want 1 (only the well-formed peer line)", len(srcs))
	}
	if srcs[0].Name != "peer2.corp.example.com" || !srcs[0].Selected() {
		t.Errorf("surviving source = %+v, want the selected peer2 line", srcs[0])
	}
}

func TestParseSourcesUnparseableReachIsNotZero(t *testing.T) {
	// A Reach value that is not valid octal ("---" from a truncated
	// capture, "888" with non-octal digits) used to fail the octal
	// parse silently, leaving Reach at 0, and the check then asserted
	// "Reach 0: none of the last 8 polls succeeded" for a source whose
	// reachability was never actually observed. The value must be
	// marked unreadable instead; a well-formed line keeps ReachOK true.
	srcs := ParseSources("MS Name/IP address  Stratum Poll Reach LastRx Last sample\n" +
		"^* ntp1.corp.example.com         1   6   ---    23   +123us[ +234us] +/-  567us\n" +
		"^+ ntp2.corp.example.com         1   6   888    45   -234us[ -123us] +/-  678us\n" +
		"^+ ntp3.corp.example.com         1   6   377    45   -234us[ -123us] +/-  678us\n")
	if len(srcs) != 3 {
		t.Fatalf("got %d sources, want 3", len(srcs))
	}
	for _, want := range []struct {
		i       int
		reachOK bool
		reach   int64
		raw     string
	}{
		{0, false, 0, "---"},
		{1, false, 0, "888"},
		{2, true, 0o377, "377"},
	} {
		s := srcs[want.i]
		if s.ReachOK != want.reachOK {
			t.Errorf("source %d ReachOK = %v, want %v", want.i, s.ReachOK, want.reachOK)
		}
		if s.Reach != want.reach {
			t.Errorf("source %d Reach = %d, want %d", want.i, s.Reach, want.reach)
		}
		if s.ReachRaw != want.raw {
			t.Errorf("source %d ReachRaw = %q, want %q", want.i, s.ReachRaw, want.raw)
		}
	}
}
