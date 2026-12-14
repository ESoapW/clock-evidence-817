# Clock synchronisation evidence note (ISO 27001 A.8.17)

Generated: 2026-11-16 20:42:41 UTC

Scope: a single-host, single-moment snapshot parsed from captured `chronyc tracking` and `chronyc sources` output. This note records what the snapshot shows and what it cannot show. **It does not certify compliance with ISO 27001 A.8.17**: the control concerns an ongoing managed process (approved sources, monitoring, change control), and no single snapshot can evidence a process.

## Host facts (from the snapshot)

- Reference ID: A9FEA97B (time1.google.com)
- Stratum: 2
- System time offset: 0.000457 s (slow of NTP time)
- Root dispersion: 0.003457 s
- Root delay: 0.012346 s
- Leap status: Normal
- Sources listed: 2
- Selected source: time1.google.com
- Approved sources (policy supplied): ntp1.corp.example.com, ntp2.corp.example.com

## Findings

| Check | Result | Evidence | A.8.17 relevance |
|---|---|---|---|
| Clock synchronised (stratum) | PASS | `Stratum         : 2` | Stratum 1-15 indicates a synchronised clock at the moment of capture. |
| Leap status normal | PASS | `Leap status     : Normal` | No leap second is pending or mishandled at capture time. |
| Root dispersion within local threshold | PASS | `Root dispersion : 0.003456789 seconds` | Root dispersion 0.0035 s is within this tool's local threshold of 1.0000 s (a configurable default, not an ISO 27001 limit). |
| System time offset magnitude | PASS | `System time     : 0.000456789 seconds slow of NTP time` | Offset magnitude 0.000457 s at capture time, within this tool's local threshold of 1.0000 s (configurable default, not an ISO 27001 limit). |
| Time sources reachable | PASS | `2 source(s) listed, all with Reach > 0` | Every configured source answered at least one of the last 8 polls. |
| A time source is selected | PASS | `^* time1.google.com              1   6   377     9    +12us[  +15us] +/-  234us` | Source time1.google.com is the selected system peer. |
| Selected source is an approved source | GAP | `^* time1.google.com              1   6   377     9    +12us[  +15us] +/-  234us` | Selected source time1.google.com is NOT on the approved list (ntp1.corp.example.com, ntp2.corp.example.com). This is the classic configuration-drift finding: the host is synchronised, but to a source the organisation never approved. |
| Sources not rejected by chronyd | PASS | `2 source(s) listed, none marked as a falseticker (x) or too variable (~)` | No listed source is marked as a falseticker (x) or as too variable (~). |

Summary: 7 check(s) passed, 1 gap(s), 0 not checked, out of 8 findings.

Verdict: 1 gap(s) an auditor is likely to raise from this snapshot. Fix the configuration causes, then re-capture and re-scan.

## What an auditor will ask next (not provided by this snapshot)

A.8.17 audits sample behaviour over the whole audit period, not one moment. Expect requests for:

- **History**: offset and synchronisation state over time (monitoring graphs, chrony logs, or an evidence archive), showing the clock stayed synchronised, not just that it was once.
- **Loss-of-sync handling**: alerts and incident records for periods when sources were unreachable or stratum hit 16, and what was done about them.
- **Approved-source governance**: who owns the approved source list, when it last changed, and the approval record for any change.
- **Change records**: configuration management history for the time service (e.g. chrony.conf changes) tying the running configuration to approved changes.
- **Fleet coverage**: the same evidence for every in-scope host, not only this one.
- **Source quality**: for stratum-1 claims, how the upstream source itself is traceable to UTC (provider statement, GPS/PTP feed records), and whether authenticated time (e.g. NTS) is used where the risk assessment requires it.
- **Leap and incident policy**: the organisation's documented approach to leap seconds and to correcting a clock found out of tolerance.
