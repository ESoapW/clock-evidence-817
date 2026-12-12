package report

import (
	"strings"
	"testing"
	"time"

	"clock-evidence-817/internal/chrony"
)

func TestRenderOmitsMissingRootDelay(t *testing.T) {
	// A capture with Root dispersion but no Root delay line must not have
	// the report assert a 0.000000 s delay: the field is simply absent.
	md := Render(Input{
		Tracking: chrony.Tracking{
			ReferenceID:      "C0A80101 (ntp1.corp.example.com)",
			Stratum:          2,
			StratumSeen:      true,
			StratumOK:        true,
			SystemOffset:     0.000123456,
			SystemOffsetOK:   true,
			SystemOffsetSeen: true,
			RootDispersion:   0.002345678,
			RootDispOK:       true,
			RootDispSeen:     true,
			LeapStatus:       "Normal",
			LeapSeen:         true,
		},
		When: time.Date(2026, 11, 23, 20, 0, 0, 0, time.UTC),
	})
	if strings.Contains(md, "Root delay") {
		t.Errorf("report asserts a root delay for a capture without one:\n%s", md)
	}
	if !strings.Contains(md, "- Root dispersion: 0.002346 s") {
		t.Errorf("root dispersion line missing:\n%s", md)
	}
}

func TestRenderShowsPresentRootDelay(t *testing.T) {
	md := Render(Input{
		Tracking: chrony.Tracking{
			RootDispersion: 0.002345678,
			RootDispOK:     true,
			RootDelay:      0.001234567,
			RootDelayOK:    true,
		},
		When: time.Date(2026, 11, 23, 20, 0, 0, 0, time.UTC),
	})
	if !strings.Contains(md, "- Root delay: 0.001235 s") {
		t.Errorf("root delay line missing or wrong:\n%s", md)
	}
}

func TestRenderUnparseableFieldsAreNotAbsent(t *testing.T) {
	// Fields present but unreadable must not be rendered as "not
	// present in output" in the host facts: the lines were in the
	// capture, only their values could not be read.
	md := Render(Input{
		Tracking: chrony.Tracking{
			StratumSeen:      true,
			StratumOK:        false,
			SystemOffsetSeen: true,
			SystemOffsetOK:   false,
			RootDispSeen:     true,
			RootDispOK:       false,
			LeapStatus:       "Normal",
			LeapSeen:         true,
		},
		When: time.Date(2026, 11, 12, 20, 0, 0, 0, time.UTC),
	})
	if strings.Contains(md, "not present in output") {
		t.Errorf("report claims a present-but-unreadable field is absent:\n%s", md)
	}
	for _, want := range []string{
		"- Stratum: present but could not be parsed",
		"- System time offset: present but could not be parsed",
		"- Root dispersion: present but could not be parsed",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("report missing line %q:\n%s", want, md)
		}
	}
}
