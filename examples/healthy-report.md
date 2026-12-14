# Clock synchronisation evidence note (ISO 27001 A.8.17)

Generated: 2026-11-16 20:42:41 UTC

Scope: a single-host, single-moment snapshot parsed from captured `chronyc tracking` and `chronyc sources` output. This note records what the snapshot shows and what it cannot show. **It does not certify compliance with ISO 27001 A.8.17**: the control concerns an ongoing managed process (approved sources, monitoring, change control), and no single snapshot can evidence a process.

## Host facts (from the snapshot)

- Reference ID: C0A80101 (ntp1.corp.example.com)
- Stratum: 2
- System time offset: 0.000123 s (fast of NTP time)
- Root dispersion: 0.002346 s
- Root delay: 0.001235 s
- Leap status: Normal
- Sources listed: 2
- Selected source: ntp1.corp.example.com
- Approved sources (policy supplied): ntp1.corp.example.com, ntp2.corp.example.com

## Findings

| Check | Result | Evidence | A.8.17 relevance |
|---|---|---|---|
| Clock synchronised (stratum) | PASS | `Stratum         : 2` | Stratum 1-15 indicates a synchronised clock at the moment of capture. |
| Leap status normal | PASS | `Leap status     : Normal` | No leap second is pending or mishandled at capture time. |
| Root dispersion within local threshold | PASS | `Root dispersion : 0.002345678 seconds` | Root dispersion 0.0023 s is within this tool's local threshold of 1.0000 s (a configurable default, not an ISO 27001 limit). |
| System time offset magnitude | PASS | `System time     : 0.000123456 seconds fast of NTP time` | Offset magnitude 0.000123 s at capture time, within this tool's local threshold of 1.0000 s (configurable default, not an ISO 27001 limit). |
| Time sources reachable | PASS | `2 source(s) listed, all with Reach > 0` | Every configured source answered at least one of the last 8 polls. |
| A time source is selected | PASS | `^* ntp1.corp.example.com         1   6   377    23   +123us[ +234us] +/-  567us` | Source ntp1.corp.example.com is the selected system peer. |
| Selected source is an approved source | PASS | `^* ntp1.corp.example.com         1   6   377    23   +123us[ +234us] +/-  567us` | Selected source ntp1.corp.example.com is on the approved list (ntp1.corp.example.com, ntp2.corp.example.com). |
| Sources not rejected by chronyd | PASS | `2 source(s) listed, none marked as a falseticker (x) or too variable (~)` | No listed source is marked as a falseticker (x) or as too variable (~). |

Summary: 8 check(s) passed, 0 gap(s), 0 not checked, out of 8 findings.

Verdict: no gaps found in this snapshot. That is a statement about this moment only; see the next section for the evidence an auditor will still require.

## What an auditor will ask next (not provided by this snapshot)

A.8.17 audits sample behaviour over the whole audit period, not one moment. Expect requests for:

- **History**: offset and synchronisation state over time (monitoring graphs, chrony logs, or an evidence archive), showing the clock stayed synchronised, not just that it was once.
- **Loss-of-sync handling**: alerts and incident records for periods when sources were unreachable or stratum hit 16, and what was done about them.
- **Approved-source governance**: who owns the approved source list, when it last changed, and the approval record for any change.
- **Change records**: configuration management history for the time service (e.g. chrony.conf changes) tying the running configuration to approved changes.
- **Fleet coverage**: the same evidence for every in-scope host, not only this one.
- **Source quality**: for stratum-1 claims, how the upstream source itself is traceable to UTC (provider statement, GPS/PTP feed records), and whether authenticated time (e.g. NTS) is used where the risk assessment requires it.
- **Leap and incident policy**: the organisation's documented approach to leap seconds and to correcting a clock found out of tolerance.
