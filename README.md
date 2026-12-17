# clock-evidence-817

Clock synchronisation audit evidence for ISO 27001 control A.8.17
(cross-mapped to NIS2 Art. 21, DORA, PCI DSS Req. 10.6).

## The problem
What fails A.8.17 audits is rarely the NTP daemon; it is the evidence:
no approved-source policy, production config silently drifted to a dead
stratum, offset data in a metrics system but nothing an auditor can hold.
Today this is sold as a manual consultancy deliverable (monthly sealed NTP
compliance reports). Observability vendors expose metrics only - no policy,
no evidence pack. This project productises the evidence layer for ordinary
chrony/ntpd fleets (not the MiFID/PTP precision layer).

## v0: single-host readiness scan (this repo, working build)
Capture `chronyc tracking` and `chronyc sources` output to files, run
`a817scan`, and get a Markdown evidence note: host facts, a findings table
(check / PASS-GAP / quoted evidence line / A.8.17 relevance), and a section
listing the evidence a single snapshot cannot provide (history, change
records, fleet coverage). The note never claims compliance: it records what
one snapshot shows and what an auditor will ask for next.

Checks performed:
- Stratum 0 or >= 16 reported as an unsynchronised-clock gap.
- Leap status other than "Normal" flagged.
- Root dispersion and system-time offset compared against configurable
  local thresholds (`-max-root-dispersion`, `-max-offset`, both default
  1.0 s). These are tool defaults, NOT ISO 27001 limits; the standard
  prescribes no numeric values, and the report says so wherever they appear.
- Every source with Reach 0 (the Reach column is octal) flagged individually.
  A Reach value that cannot be read as octal is flagged as a gap of its own
  (the snapshot cannot evidence reachability), not reported as Reach 0.
- NTP peers count as sources: a `=` line in `chronyc sources` (a peer, as
  opposed to a `^` server) is parsed, checked and policy-compared like any
  server, including for the selected-source check. A locally connected
  reference clock (`#`, e.g. `#* GPS0`) is not counted as a source: its name
  is a reference ID, not a host, so it cannot be compared against an
  approved-source list by name.
- Sources chronyd itself rejects are flagged: a source marked `x`
  (falseticker: its time disagrees with a majority of the other sources)
  or `~` (its time is too variable to use) is a gap, even when it answers
  every poll (Reach 377). A `?` source is not flagged by this check: it
  also covers sources with too few measurements yet, and an unreachable
  `?` source is already caught by the Reach 0 finding. With no sources
  listed at all this check is NOT CHECKED; the missing-sources gap is
  reported by the reachability check.
- Sources present but none selected (`^*`) flagged; if no sources are
  listed at all, the selected-source check is a gap too (it used to
  disappear from the report in that case).
- Selected source compared against an approved-source policy file; running
  without a policy is itself reported as a gap, because A.8.17 is about
  synchronising to *approved* sources.

### Build

Requires Go (1.22+). Standard library only, no external modules.

    go build -o bin/a817scan ./cmd/a817scan
    go test ./...

### Usage

On the host (or from any capture pipeline):

    chronyc tracking > tracking.txt
    chronyc sources  > sources.txt

Then:

    ./bin/a817scan -tracking tracking.txt -sources sources.txt \
        -policy policy.txt -out report.md

Flags:
- `-tracking`, `-sources`: captured chronyc output files (both required).
- `-policy`: approved-source list. Text format: one hostname/IP per line,
  `#` comments allowed. JSON format: an array of strings, or an object
  with an `approved_sources` array. Optional, but omitting it makes the
  approved-source check a GAP finding.
- `-out`: write the report to this file; default is stdout.
- `-max-root-dispersion`, `-max-offset`: thresholds in seconds (see above).

Exit codes: 0 = no gaps found, 1 = gaps found, 2 = usage or I/O error,
so the scan can gate a CI job or a pre-audit checklist.

Worked examples against the fixtures in `testdata/` are in `examples/`
(healthy host, unsynchronised host, host synced to an unapproved public
source).

## Later (only if validation passes)
Fleet agent (Go), central approved-source policy, drift alerting
(stratum >= 16, reach 0, source not in policy), 90-day evidence store,
one-click sealed evidence pack per framework.

## Status
v0 works and is tested (`go test ./...` covers the parsers, the policy
loader and the check engine against the three fixtures in `testdata/`).
Validation stage, free tool. No payments until the operator's immigration
permission allows charging (target autumn 2027). See VALIDATION.md.
