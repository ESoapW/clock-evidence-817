// Package chrony parses captured `chronyc tracking` and `chronyc sources`
// output. It works on text captured to a file; it never talks to a live
// chronyd.
package chrony

import (
	"math"
	"strconv"
	"strings"
)

// parseSeconds parses a seconds value from a chronyc field. NaN and
// infinities parse without error in strconv.ParseFloat, but they are
// not measurements: a field holding one must be treated as unparseable
// (the OK flag stays false), not as a value that then passes every
// threshold comparison, because every comparison with NaN is false.
func parseSeconds(s string) (float64, bool) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// Tracking is the parsed content of `chronyc tracking`.
type Tracking struct {
	ReferenceID   string // e.g. "C0A80101 (ntp1.corp.example.com)" or "00000000 ()"
	ReferenceName string // name/IP inside the parentheses, "" if none
	Stratum       int    // 0 = unknown, 16 = unsynchronised
	StratumSeen   bool   // the Stratum line was present at all
	StratumOK     bool   // the Stratum field parsed to an integer (a
	// present-but-unreadable value must not be reported as "no Stratum
	// field found", nor as stratum 0)
	SystemOffset     float64 // seconds, signed: positive = fast, negative = slow
	SystemOffsetOK   bool    // the System time field parsed to a finite value
	SystemOffsetSeen bool    // the System time line was present at all
	RootDelay        float64 // seconds
	RootDelayOK      bool    // the Root delay field parsed (a missing or
	// unparseable value must not be reported as 0)
	RootDispersion float64 // seconds
	RootDispOK     bool    // the Root dispersion field parsed to a finite value
	RootDispSeen   bool    // the Root dispersion line was present at all
	LeapStatus     string  // "Normal", "Insert second", "Not synchronised", ...
	LeapSeen       bool

	// Raw evidence lines, keyed by field name, for quoting in reports.
	Raw map[string]string
}

// ParseTracking parses the lines of `chronyc tracking` output.
func ParseTracking(text string) Tracking {
	t := Tracking{Raw: map[string]string{}}
	for _, ln := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(ln, ":")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		switch key {
		case "Reference ID":
			t.ReferenceID = val
			t.Raw["reference"] = strings.TrimSpace(ln)
			if i := strings.Index(val, "("); i >= 0 {
				if j := strings.Index(val[i:], ")"); j > 0 {
					t.ReferenceName = strings.TrimSpace(val[i+1 : i+j])
				}
			}
		case "Stratum":
			t.StratumSeen = true
			if n, err := strconv.Atoi(val); err == nil {
				t.Stratum = n
				t.StratumOK = true
			}
			t.Raw["stratum"] = strings.TrimSpace(ln)
		case "System time":
			// "0.000123456 seconds fast of NTP time" / "... slow of NTP time"
			t.Raw["offset"] = strings.TrimSpace(ln)
			t.SystemOffsetSeen = true
			f := strings.Fields(val)
			if len(f) >= 3 {
				if mag, ok := parseSeconds(f[0]); ok {
					t.SystemOffset = mag
					if f[2] == "slow" {
						t.SystemOffset = -mag
					}
					t.SystemOffsetOK = true
				}
			}
		case "Root delay":
			t.Raw["rootdelay"] = strings.TrimSpace(ln)
			if f := strings.Fields(val); len(f) >= 1 {
				if d, ok := parseSeconds(f[0]); ok {
					t.RootDelay = d
					t.RootDelayOK = true
				}
			}
		case "Root dispersion":
			t.Raw["dispersion"] = strings.TrimSpace(ln)
			t.RootDispSeen = true
			if f := strings.Fields(val); len(f) >= 1 {
				if d, ok := parseSeconds(f[0]); ok {
					t.RootDispersion = d
					t.RootDispOK = true
				}
			}
		case "Leap status":
			t.LeapStatus = val
			t.LeapSeen = true
			t.Raw["leap"] = strings.TrimSpace(ln)
		}
	}
	return t
}

// Source is one parsed line of `chronyc sources`.
type Source struct {
	Name    string // hostname or IP as printed
	State   byte   // '*', '+', '-', '?', 'x', '~'
	Stratum int
	Poll    int
	Reach   int64 // decoded from the octal Reach column; 0 = never reached
	ReachOK bool  // the Reach column parsed as octal (an unparseable
	// value must not be reported as Reach 0)
	ReachRaw string
	LastRx   string
	Raw      string // the full original line, for evidence quoting
}

// Selected reports whether this source is the currently selected
// system peer (the '*' state in chronyc sources).
func (s Source) Selected() bool { return s.State == '*' }

// ParseSources parses the lines of `chronyc sources` output. Header and
// separator lines are ignored; only server lines (mode '^') and peer
// lines (mode '=') are sources. A local reference clock ('#' mode, e.g.
// a selected `#* GPS0` line) is deliberately not a source here: its name
// is a reference ID, not a host, so the approved-source check could not
// compare it against a policy by name, and a host disciplined to a GPS
// receiver would otherwise be flagged as using an unapproved source.
// (chronyc(1), "sources": the M column is '^' server, '=' peer, '#'
// local reference clock.)
func ParseSources(text string) []Source {
	var out []Source
	for _, ln := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(ln)
		if len(trimmed) < 2 || (trimmed[0] != '^' && trimmed[0] != '=') {
			continue
		}
		f := strings.Fields(trimmed)
		if len(f) < 6 || len(f[0]) < 2 {
			// Not a source line: too few fields, or the mode/state field
			// is a bare "^" or "=" with no state character (f[0][1]
			// below would panic). Malformed lines are skipped, as with
			// headers.
			continue
		}
		s := Source{
			Name:     f[1],
			State:    f[0][1],
			ReachRaw: f[4],
			LastRx:   f[5],
			Raw:      trimmed,
		}
		s.Stratum, _ = strconv.Atoi(f[2])
		s.Poll, _ = strconv.Atoi(f[3])
		// The Reach column is an octal bitmask of the last 8 polls.
		// If it does not parse as octal (a corrupted capture), the
		// source is kept but ReachOK stays false: the check must say
		// the value is unreadable, not claim Reach 0.
		if r, err := strconv.ParseInt(f[4], 8, 64); err == nil {
			s.Reach = r
			s.ReachOK = true
		}
		out = append(out, s)
	}
	return out
}
