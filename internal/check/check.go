// Package check runs the A.8.17 readiness checks over parsed chrony data.
//
// A "gap" means: this is a finding an ISO 27001 auditor is likely to raise
// or ask about, based on this snapshot alone. A "pass" means only that
// this snapshot shows no problem for that check. Nothing here certifies
// compliance: A.8.17 is about synchronisation to approved sources as an
// ongoing, managed process, and one snapshot cannot evidence a process.
package check

import (
	"fmt"
	"math"

	"clock-evidence-817/internal/chrony"
	"clock-evidence-817/internal/policy"
)

// Result of a single check.
type Result string

const (
	Pass       Result = "PASS"
	Gap        Result = "GAP"
	NotChecked Result = "NOT CHECKED"
)

// Finding is one row of the evidence report.
type Finding struct {
	Check    string
	Result   Result
	Evidence string // quoted line from the input, or a factual statement
	Note     string // why this matters for A.8.17
}

// Options tunes the numeric thresholds. These thresholds are operational
// defaults chosen by this tool, NOT limits set by ISO 27001: the standard
// does not prescribe numeric offset or dispersion limits.
type Options struct {
	MaxRootDispersion float64 // seconds; default 1.0
	MaxSystemOffset   float64 // seconds; default 1.0
}

// Run executes all checks. pol may be nil, in which case the
// approved-source check is reported as a gap in its own right: A.8.17
// expects synchronisation against approved sources, and a scan run
// without the approved list cannot evidence that.
func Run(t chrony.Tracking, sources []chrony.Source, pol *policy.Policy, opts Options) []Finding {
	var out []Finding

	// 1. Synchronisation state via stratum.
	switch {
	case !t.StratumSeen:
		out = append(out, Finding{
			Check:    "Clock synchronised (stratum)",
			Result:   Gap,
			Evidence: "no Stratum field found in tracking output",
			Note:     "Without a stratum the snapshot cannot show the clock is synchronised at all.",
		})
	case !t.StratumOK:
		// The line is present but its value is not a number: say so and
		// quote the line, instead of claiming the field is absent.
		out = append(out, Finding{
			Check:    "Clock synchronised (stratum)",
			Result:   Gap,
			Evidence: t.Raw["stratum"],
			Note:     "The Stratum value in this capture could not be read as a number, so the snapshot cannot show whether the clock is synchronised. Re-capture the tracking output and check the line.",
		})
	case t.Stratum == 0 || t.Stratum >= 16:
		out = append(out, Finding{
			Check:    "Clock synchronised (stratum)",
			Result:   Gap,
			Evidence: t.Raw["stratum"],
			Note:     "Stratum 16 means chrony itself reports the clock as unsynchronised. An auditor will treat timestamps from this host as unreliable for the affected period.",
		})
	default:
		out = append(out, Finding{
			Check:    "Clock synchronised (stratum)",
			Result:   Pass,
			Evidence: t.Raw["stratum"],
			Note:     "Stratum 1-15 indicates a synchronised clock at the moment of capture.",
		})
	}

	// 2. Leap status.
	switch {
	case !t.LeapSeen:
		out = append(out, Finding{
			Check:    "Leap status normal",
			Result:   Gap,
			Evidence: "no Leap status field found in tracking output",
			Note:     "Leap handling state is part of basic clock health evidence.",
		})
	case t.LeapStatus != "Normal":
		out = append(out, Finding{
			Check:    "Leap status normal",
			Result:   Gap,
			Evidence: t.Raw["leap"],
			Note:     fmt.Sprintf("Leap status %q is not \"Normal\"; around a leap event or in a not-synchronised state, log timestamps can be ambiguous.", t.LeapStatus),
		})
	default:
		out = append(out, Finding{
			Check:    "Leap status normal",
			Result:   Pass,
			Evidence: t.Raw["leap"],
			Note:     "No leap second is pending or mishandled at capture time.",
		})
	}

	// 3. Root dispersion against the tool's configurable default.
	switch {
	case !t.RootDispSeen:
		out = append(out, Finding{
			Check:    "Root dispersion within local threshold",
			Result:   Gap,
			Evidence: "no Root dispersion field found in tracking output",
			Note:     "Root dispersion bounds the estimated worst-case clock error; auditors may ask for it when accuracy claims are made.",
		})
	case !t.RootDispOK:
		// The line is present but its value is not a finite number
		// ("nan", "n/a", ...): quote the line instead of claiming the
		// field is absent.
		out = append(out, Finding{
			Check:    "Root dispersion within local threshold",
			Result:   Gap,
			Evidence: t.Raw["dispersion"],
			Note:     "The Root dispersion value in this capture could not be read as a number, so the snapshot cannot evidence the worst-case clock error. Re-capture the tracking output and check the line.",
		})
	case t.RootDispersion > opts.MaxRootDispersion:
		out = append(out, Finding{
			Check:    "Root dispersion within local threshold",
			Result:   Gap,
			Evidence: t.Raw["dispersion"],
			Note:     fmt.Sprintf("Root dispersion %.4f s exceeds this tool's local threshold of %.4f s. The threshold is a configurable default, not an ISO 27001 limit; the underlying point is that estimated clock error is large.", t.RootDispersion, opts.MaxRootDispersion),
		})
	default:
		out = append(out, Finding{
			Check:    "Root dispersion within local threshold",
			Result:   Pass,
			Evidence: t.Raw["dispersion"],
			Note:     fmt.Sprintf("Root dispersion %.4f s is within this tool's local threshold of %.4f s (a configurable default, not an ISO 27001 limit).", t.RootDispersion, opts.MaxRootDispersion),
		})
	}

	// 4. System time offset magnitude (always reported).
	switch {
	case !t.SystemOffsetSeen:
		out = append(out, Finding{
			Check:    "System time offset magnitude",
			Result:   Gap,
			Evidence: "no System time field found in tracking output",
			Note:     "The current offset is the most basic accuracy figure in the snapshot.",
		})
	case !t.SystemOffsetOK:
		// The line is present but its value is not a finite number:
		// quote the line instead of claiming the field is absent.
		out = append(out, Finding{
			Check:    "System time offset magnitude",
			Result:   Gap,
			Evidence: t.Raw["offset"],
			Note:     "The System time value in this capture could not be read as a number, so the snapshot cannot evidence the current offset. Re-capture the tracking output and check the line.",
		})
	case math.Abs(t.SystemOffset) > opts.MaxSystemOffset:
		out = append(out, Finding{
			Check:    "System time offset magnitude",
			Result:   Gap,
			Evidence: t.Raw["offset"],
			Note:     fmt.Sprintf("Offset magnitude %.4f s exceeds this tool's local threshold of %.4f s (configurable default, not an ISO 27001 limit).", math.Abs(t.SystemOffset), opts.MaxSystemOffset),
		})
	default:
		out = append(out, Finding{
			Check:    "System time offset magnitude",
			Result:   Pass,
			Evidence: t.Raw["offset"],
			Note:     fmt.Sprintf("Offset magnitude %.6f s at capture time, within this tool's local threshold of %.4f s (configurable default, not an ISO 27001 limit).", math.Abs(t.SystemOffset), opts.MaxSystemOffset),
		})
	}

	// 5. Source reachability, one finding per unreachable source.
	if len(sources) == 0 {
		out = append(out, Finding{
			Check:    "Time sources reachable",
			Result:   Gap,
			Evidence: "no source lines found in sources output",
			Note:     "A host with no configured or reachable sources cannot stay synchronised.",
		})
	} else {
		unreachable := 0
		unreadable := 0
		for _, s := range sources {
			switch {
			case !s.ReachOK:
				unreadable++
				out = append(out, Finding{
					Check:    "Time sources reachable",
					Result:   Gap,
					Evidence: s.Raw,
					Note:     fmt.Sprintf("Source %s has an unreadable Reach value %q: the column could not be read as an octal bitmask, so this snapshot cannot evidence whether the source answered recent polls. Re-capture the sources output and check the line.", s.Name, s.ReachRaw),
				})
			case s.Reach == 0:
				unreachable++
				out = append(out, Finding{
					Check:    "Time sources reachable",
					Result:   Gap,
					Evidence: s.Raw,
					Note:     fmt.Sprintf("Source %s has Reach 0: none of the last 8 polls succeeded. Either the source is down, blocked, or the configuration is stale.", s.Name),
				})
			}
		}
		if unreachable == 0 && unreadable == 0 {
			out = append(out, Finding{
				Check:    "Time sources reachable",
				Result:   Pass,
				Evidence: fmt.Sprintf("%d source(s) listed, all with Reach > 0", len(sources)),
				Note:     "Every configured source answered at least one of the last 8 polls.",
			})
		}
	}

	// 6. A source is actually selected.
	var selected *chrony.Source
	for i := range sources {
		if sources[i].Selected() {
			selected = &sources[i]
			break
		}
	}
	switch {
	case len(sources) == 0:
		// No source lines at all: the check must still appear as a gap.
		// Before, this case fell through every branch and the finding
		// silently vanished from the report, so the selected-source
		// question went unanswered on exactly the hosts where it
		// matters most (nothing configured or nothing captured).
		out = append(out, Finding{
			Check:    "A time source is selected",
			Result:   Gap,
			Evidence: "no source lines found in sources output",
			Note:     "No sources are listed at all, so chrony has nothing to select as the system peer; the clock cannot be disciplined to any source.",
		})
	case selected == nil:
		out = append(out, Finding{
			Check:    "A time source is selected",
			Result:   Gap,
			Evidence: "sources are listed but none carries the '*' selected state",
			Note:     "chrony has not selected any source to discipline the clock, whatever the configured list says.",
		})
	case selected != nil:
		out = append(out, Finding{
			Check:    "A time source is selected",
			Result:   Pass,
			Evidence: selected.Raw,
			Note:     fmt.Sprintf("Source %s is the selected system peer.", selected.Name),
		})
	}

	// 7. Selected source is on the approved list.
	switch {
	case pol == nil:
		out = append(out, Finding{
			Check:    "Selected source is an approved source",
			Result:   Gap,
			Evidence: "scan was run without an approved-source policy file",
			Note:     "A.8.17 requires clocks to be synchronised to approved time sources. Without the approved list, this snapshot cannot evidence that the host uses one.",
		})
	case selected == nil:
		out = append(out, Finding{
			Check:    "Selected source is an approved source",
			Result:   NotChecked,
			Evidence: "no selected source to compare against the policy",
			Note:     "Policy comparison is only meaningful once a source is selected.",
		})
	case pol.Allows(selected.Name):
		out = append(out, Finding{
			Check:    "Selected source is an approved source",
			Result:   Pass,
			Evidence: selected.Raw,
			Note:     fmt.Sprintf("Selected source %s is on the approved list (%s).", selected.Name, joinNames(pol)),
		})
	default:
		out = append(out, Finding{
			Check:    "Selected source is an approved source",
			Result:   Gap,
			Evidence: selected.Raw,
			Note:     fmt.Sprintf("Selected source %s is NOT on the approved list (%s). This is the classic configuration-drift finding: the host is synchronised, but to a source the organisation never approved.", selected.Name, joinNames(pol)),
		})
	}

	// 8. No source is rejected by chronyd as a falseticker or too
	// variable. A source can answer every poll (Reach 377) and still be
	// unusable: chronyd marks it 'x' when its time disagrees with a
	// majority of the other sources, and '~' when its time varies too
	// much to use. The reachability check above cannot see that, so a
	// host syncing next to a falseticker would otherwise get a clean
	// report on source quality. (chronyc(1), "sources": 'x' =
	// falseticker, '~' = too much variability.) The '?' state is
	// deliberately not flagged here: it also covers sources that simply
	// have too few measurements yet, e.g. just after chronyd started,
	// and an unreachable '?' source is already caught by the Reach 0
	// finding.
	if len(sources) == 0 {
		out = append(out, Finding{
			Check:    "Sources not rejected by chronyd",
			Result:   NotChecked,
			Evidence: "no source lines found in sources output",
			Note:     "With no sources listed there is nothing to check for rejection; the missing-sources gap is reported by the reachability check.",
		})
	} else {
		rejected := 0
		for _, s := range sources {
			var reason string
			switch s.State {
			case 'x':
				reason = "a falseticker: chronyd considers its time inconsistent with a majority of the other sources"
			case '~':
				reason = "too variable: chronyd considers its time too variable to use for synchronisation"
			default:
				continue
			}
			rejected++
			out = append(out, Finding{
				Check:    "Sources not rejected by chronyd",
				Result:   Gap,
				Evidence: s.Raw,
				Note:     fmt.Sprintf("Source %s is marked %q (%s), so chronyd excludes it from synchronisation. A configured source that chronyd itself rejects should be investigated, repaired or removed from the configuration; leaving it in place means the host keeps polling a source it will never use.", s.Name, string(s.State), reason),
			})
		}
		if rejected == 0 {
			out = append(out, Finding{
				Check:    "Sources not rejected by chronyd",
				Result:   Pass,
				Evidence: fmt.Sprintf("%d source(s) listed, none marked as a falseticker (x) or too variable (~)", len(sources)),
				Note:     "No listed source is marked as a falseticker (x) or as too variable (~).",
			})
		}
	}

	return out
}

func joinNames(p *policy.Policy) string {
	names := p.Names()
	s := ""
	for i, n := range names {
		if i > 0 {
			s += ", "
		}
		s += n
	}
	return s
}

// Gaps counts findings with the Gap result.
func Gaps(findings []Finding) int {
	n := 0
	for _, f := range findings {
		if f.Result == Gap {
			n++
		}
	}
	return n
}
