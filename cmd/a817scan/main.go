// a817scan: single-host ISO 27001 A.8.17 readiness scan.
//
// It parses captured `chronyc tracking` and `chronyc sources` output from
// files, optionally compares the selected source against an approved-source
// policy file, and writes a Markdown evidence note.
//
// Exit codes: 0 = no gaps found, 1 = gaps found, 2 = usage or I/O error.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"clock-evidence-817/internal/check"
	"clock-evidence-817/internal/chrony"
	"clock-evidence-817/internal/policy"
	"clock-evidence-817/internal/report"
)

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "a817scan: "+format+"\n", args...)
	os.Exit(2)
}

func main() {
	trackingPath := flag.String("tracking", "", "file containing captured `chronyc tracking` output (required)")
	sourcesPath := flag.String("sources", "", "file containing captured `chronyc sources` output (required)")
	policyPath := flag.String("policy", "", "approved-source policy file (text: one host per line, or JSON list/object); if omitted, the approved-source check is reported as a gap")
	outPath := flag.String("out", "", "write the Markdown report to this file instead of stdout")
	maxDisp := flag.Float64("max-root-dispersion", 1.0, "root dispersion threshold in seconds (local default, not an ISO 27001 limit)")
	maxOffset := flag.Float64("max-offset", 1.0, "system time offset threshold in seconds (local default, not an ISO 27001 limit)")
	flag.Parse()

	if *trackingPath == "" || *sourcesPath == "" {
		flag.Usage()
		fatal("-tracking and -sources are both required")
	}

	trackingRaw, err := os.ReadFile(*trackingPath)
	if err != nil {
		fatal("read tracking file: %v", err)
	}
	sourcesRaw, err := os.ReadFile(*sourcesPath)
	if err != nil {
		fatal("read sources file: %v", err)
	}

	var pol *policy.Policy
	if *policyPath != "" {
		raw, err := os.ReadFile(*policyPath)
		if err != nil {
			fatal("read policy file: %v", err)
		}
		p, err := policy.Load(string(raw))
		if err != nil {
			fatal("policy file: %v", err)
		}
		pol = &p
	}

	tracking := chrony.ParseTracking(string(trackingRaw))
	sources := chrony.ParseSources(string(sourcesRaw))
	findings := check.Run(tracking, sources, pol, check.Options{
		MaxRootDispersion: *maxDisp,
		MaxSystemOffset:   *maxOffset,
	})

	md := report.Render(report.Input{
		Tracking: tracking,
		Sources:  sources,
		Policy:   pol,
		Findings: findings,
		When:     time.Now(),
	})

	if *outPath != "" {
		if err := os.WriteFile(*outPath, []byte(md), 0o644); err != nil {
			fatal("write report: %v", err)
		}
		fmt.Fprintf(os.Stderr, "report written to %s (%d gap(s))\n", *outPath, check.Gaps(findings))
	} else {
		fmt.Print(md)
	}

	if check.Gaps(findings) > 0 {
		os.Exit(1)
	}
}
