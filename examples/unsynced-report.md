# Clock synchronisation evidence note (ISO 27001 A.8.17)

Generated: 2026-11-16 20:42:41 UTC

Scope: a single-host, single-moment snapshot parsed from captured `chronyc tracking` and `chronyc sources` output. This note records what the snapshot shows and what it cannot show. **It does not certify compliance with ISO 27001 A.8.17**: the control concerns an ongoing managed process (approved sources, monitoring, change control), and no single snapshot can evidence a process.

## Host facts (from the snapshot)

- Reference ID: 00000000 ()
- Stratum: 16
- System time offset: 0.000000 s (fast of NTP time)
- Root dispersion: 12.345679 s
- Root delay: 0.000000 s
- Leap status: Not synchronised
- Sources listed: 2
- Selected source: none
- Approved sources (policy supplied): ntp1.corp.example.com, ntp2.corp.example.com

## Findings

| Check | Result | Evidence | A.8.17 relevance |
|---|---|---|---|
| Clock synchronised (stratum) | GAP | `Stratum         : 16` | Stratum 16 means chrony itself reports the clock as unsynchronised. An auditor will treat timestamps from this host as unreliable for the affected period. |
| Leap status normal | GAP | `Leap status     : Not synchronised` | Leap status "Not synchronised" is not "Normal"; around a leap event or in a not-synchronised state, log timestamps can be ambiguous. |
| Root dispersion within local threshold | GAP | `Root dispersion : 12.345678901 seconds` | Root dispersion 12.3457 s exceeds this tool's local threshold of 1.0000 s. The threshold is a configurable default, not an ISO 27001 limit; the underlying point is that estimated clock error is large. |
| System time offset magnitude | PASS | `System time     : 0.000000000 seconds fast of NTP time` | Offset magnitude 0.000000 s at capture time, within this tool's local threshold of 1.0000 s (configurable default, not an ISO 27001 limit). |
| Time sources reachable | GAP | `^? ntp1.corp.example.com         0   6     0     -     +0ns[   +0ns] +/-    0ns` | Source ntp1.corp.example.com has Reach 0: none of the last 8 polls succeeded. Either the source is down, blocked, or the configuration is stale. |
| Time sources reachable | GAP | `^? ntp2.corp.example.com         0   6     0     -     +0ns[   +0ns] +/-    0ns` | Source ntp2.corp.example.com has Reach 0: none of the last 8 polls succeeded. Either the source is down, blocked, or the configuration is stale. |
| A time source is selected | GAP | `sources are listed but none carries the '*' selected state` | chrony has not selected any source to discipline the clock, whatever the configured list says. |
| Selected source is an approved source | NOT CHECKED | `no selected source to compare against the policy` | Policy comparison is only meaningful once a source is selected. |
| Sources not rejected by chronyd | PASS | `2 source(s) listed, none marked as a falseticker (x) or too variable (~)` | No listed source is marked as a falseticker (x) or as too variable (~). |

Summary: 2 check(s) passed, 6 gap(s), 1 not checked, out of 9 findings.

Verdict: 6 gap(s) an auditor is likely to raise from this snapshot. Fix the configuration causes, then re-capture and re-scan.

## What an auditor will ask next (not provided by this snapshot)

A.8.17 audits sample behaviour over the whole audit period, not one moment. Expect requests for:

- **History**: offset and synchronisation state over time (monitoring graphs, chrony logs, or an evidence archive), showing the clock stayed synchronised, not just that it was once.
- **Loss-of-sync handling**: alerts and incident records for periods when sources were unreachable or stratum hit 16, and what was done about them.
- **Approved-source governance**: who owns the approved source list, when it last changed, and the approval record for any change.
- **Change records**: configuration management history for the time service (e.g. chrony.conf changes) tying the running configuration to approved changes.
- **Fleet coverage**: the same evidence for every in-scope host, not only this one.
- **Source quality**: for stratum-1 claims, how the upstream source itself is traceable to UTC (provider statement, GPS/PTP feed records), and whether authenticated time (e.g. NTS) is used where the risk assessment requires it.
- **Leap and incident policy**: the organisation's documented approach to leap seconds and to correcting a clock found out of tolerance.
