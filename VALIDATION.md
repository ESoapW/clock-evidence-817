# Validation plan: clock-evidence-817

## Hypothesis
ISO 27001 consultants and ISMS owners will run the free single-host scan on
real client machines and ask for the fleet version, because assembling time
evidence by hand is recurring pain in every audit cycle.

## Build order
1. Parser + checks for chronyc tracking/sources (this scaffold).
2. Evidence-gap report mapped to A.8.17, then NIS2 / PCI DSS 10.6 wording.
3. ntpd and systemd-timesyncd input formats.
4. Fleet agent + evidence store (only past the gate).

## Gate (4 weeks from first consultant outreach)
- Continue if: >= 5 consultants/ISMS owners run it on real hosts, or >= 2
  ask about a fleet/white-label version.
- Kill if: feedback is "nice, but our ticketing checklist already covers it"
  from most testers (means the pain is not real at this layer).

## Distribution
ISMS consultant communities, ISO 27001 forums, SRE channels. The free scan
is the lead magnet; consultants are the resale channel.
