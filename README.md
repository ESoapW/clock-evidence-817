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

## v0: single-host readiness scan (this repo, validation build)
Paste or pipe `chronyc tracking` and `chronyc sources` output; get a
readiness report: stratum sanity, source reachability, approved-source
policy check, and the evidence gaps an auditor will flag.

## Later (only if validation passes)
Fleet agent (Go), central approved-source policy, drift alerting
(stratum >= 16, reach 0, source not in policy), 90-day evidence store,
one-click sealed evidence pack per framework.

## Status
Validation stage, free tool. No payments until the operator's immigration
permission allows charging (target autumn 2027). See VALIDATION.md.
