// Package report renders scan findings as a Markdown evidence note.
package report

import (
	"fmt"
	"strings"
	"time"

	"clock-evidence-817/internal/check"
	"clock-evidence-817/internal/chrony"
	"clock-evidence-817/internal/policy"
)

// Input bundles everything a report needs.
type Input struct {
	Tracking chrony.Tracking
	Sources  []chrony.Source
	Policy   *policy.Policy // nil if the scan ran without one
	Findings []check.Finding
	When     time.Time // capture/report time, supplied by the caller
}

// Render produces the Markdown evidence note.
func Render(in Input) string {
	var b strings.Builder
	t := in.Tracking

	b.WriteString("# Clock synchronisation evidence note (ISO 27001 A.8.17)\n\n")
	fmt.Fprintf(&b, "Generated: %s\n\n", in.When.UTC().Format("2006-01-02 15:04:05 UTC"))
	b.WriteString("Scope: a single-host, single-moment snapshot parsed from captured " +
		"`chronyc tracking` and `chronyc sources` output. This note records what the " +
		"snapshot shows and what it cannot show. **It does not certify compliance with " +
		"ISO 27001 A.8.17**: the control concerns an ongoing managed process (approved " +
		"sources, monitoring, change control), and no single snapshot can evidence a process.\n\n")

	b.WriteString("## Host facts (from the snapshot)\n\n")
	fmt.Fprintf(&b, "- Reference ID: %s\n", orDash(t.ReferenceID))
	if t.StratumOK {
		fmt.Fprintf(&b, "- Stratum: %d\n", t.Stratum)
	} else if t.StratumSeen {
		b.WriteString("- Stratum: present but could not be parsed\n")
	} else {
		b.WriteString("- Stratum: not present in output\n")
	}
	if t.SystemOffsetOK {
		dir := "fast"
		if t.SystemOffset < 0 {
			dir = "slow"
		}
		fmt.Fprintf(&b, "- System time offset: %.6f s (%s of NTP time)\n", abs(t.SystemOffset), dir)
	} else if t.SystemOffsetSeen {
		b.WriteString("- System time offset: present but could not be parsed\n")
	} else {
		b.WriteString("- System time offset: not present in output\n")
	}
	if t.RootDispOK {
		fmt.Fprintf(&b, "- Root dispersion: %.6f s\n", t.RootDispersion)
	} else if t.RootDispSeen {
		b.WriteString("- Root dispersion: present but could not be parsed\n")
	}
	// Root delay is printed only when the field actually parsed: a missing
	// or unparseable value must not be reported as 0.000000 s in an
	// evidence note.
	if t.RootDelayOK {
		fmt.Fprintf(&b, "- Root delay: %.6f s\n", t.RootDelay)
	}
	if t.LeapSeen {
		fmt.Fprintf(&b, "- Leap status: %s\n", t.LeapStatus)
	}
	fmt.Fprintf(&b, "- Sources listed: %d\n", len(in.Sources))
	sel := selectedName(in.Sources)
	if sel != "" {
		fmt.Fprintf(&b, "- Selected source: %s\n", sel)
	} else {
		b.WriteString("- Selected source: none\n")
	}
	if in.Policy != nil {
		fmt.Fprintf(&b, "- Approved sources (policy supplied): %s\n", strings.Join(in.Policy.Names(), ", "))
	} else {
		b.WriteString("- Approved sources (policy supplied): none supplied\n")
	}
	b.WriteString("\n")

	b.WriteString("## Findings\n\n")
	b.WriteString("| Check | Result | Evidence | A.8.17 relevance |\n")
	b.WriteString("|---|---|---|---|\n")
	for _, f := range in.Findings {
		fmt.Fprintf(&b, "| %s | %s | `%s` | %s |\n",
			esc(f.Check), f.Result, esc(f.Evidence), esc(f.Note))
	}
	b.WriteString("\n")

	gaps := check.Gaps(in.Findings)
	fmt.Fprintf(&b, "Summary: %d check(s) passed, %d gap(s), %d not checked, out of %d findings.\n\n",
		countResult(in.Findings, check.Pass), gaps,
		countResult(in.Findings, check.NotChecked), len(in.Findings))
	if gaps == 0 {
		b.WriteString("Verdict: no gaps found in this snapshot. That is a statement about " +
			"this moment only; see the next section for the evidence an auditor will " +
			"still require.\n\n")
	} else {
		fmt.Fprintf(&b, "Verdict: %d gap(s) an auditor is likely to raise from this snapshot. "+
			"Fix the configuration causes, then re-capture and re-scan.\n\n", gaps)
	}

	b.WriteString("## What an auditor will ask next (not provided by this snapshot)\n\n")
	b.WriteString("A.8.17 audits sample behaviour over the whole audit period, not one moment. " +
		"Expect requests for:\n\n")
	b.WriteString("- **History**: offset and synchronisation state over time (monitoring graphs, " +
		"chrony logs, or an evidence archive), showing the clock stayed synchronised, not just that it was once.\n")
	b.WriteString("- **Loss-of-sync handling**: alerts and incident records for periods when sources " +
		"were unreachable or stratum hit 16, and what was done about them.\n")
	b.WriteString("- **Approved-source governance**: who owns the approved source list, when it last " +
		"changed, and the approval record for any change.\n")
	b.WriteString("- **Change records**: configuration management history for the time service " +
		"(e.g. chrony.conf changes) tying the running configuration to approved changes.\n")
	b.WriteString("- **Fleet coverage**: the same evidence for every in-scope host, not only this one.\n")
	b.WriteString("- **Source quality**: for stratum-1 claims, how the upstream source itself is " +
		"traceable to UTC (provider statement, GPS/PTP feed records), and whether authenticated " +
		"time (e.g. NTS) is used where the risk assessment requires it.\n")
	b.WriteString("- **Leap and incident policy**: the organisation's documented approach to leap " +
		"seconds and to correcting a clock found out of tolerance.\n")

	return b.String()
}

func orDash(s string) string {
	if s == "" {
		return "(not present)"
	}
	return s
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

func selectedName(sources []chrony.Source) string {
	for _, s := range sources {
		if s.Selected() {
			return s.Name
		}
	}
	return ""
}

func countResult(findings []check.Finding, r check.Result) int {
	n := 0
	for _, f := range findings {
		if f.Result == r {
			n++
		}
	}
	return n
}

// esc makes a string safe for a Markdown table cell.
func esc(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}
