// Package policy loads the approved time-source list a host is expected
// to synchronise against. Two formats are supported:
//
//   - Text: one hostname or IP per line; blank lines and lines starting
//     with '#' are ignored.
//   - JSON: either a plain array of strings, or an object with an
//     "approved_sources" (or "approved") array of strings.
package policy

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Policy is a set of approved source names, stored lower-cased.
type Policy struct {
	Approved map[string]bool
}

// Load parses policy content in either supported format.
func Load(content string) (Policy, error) {
	p := Policy{Approved: map[string]bool{}}
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return p, fmt.Errorf("policy file is empty")
	}
	switch trimmed[0] {
	case '[':
		var list []string
		if err := json.Unmarshal([]byte(trimmed), &list); err != nil {
			return p, fmt.Errorf("parse JSON policy: %w", err)
		}
		for _, s := range list {
			p.add(s)
		}
	case '{':
		// Decode into a struct with only the known list keys, so extra
		// fields (version, owner, last-updated, ...) in the object do
		// not break loading: they are metadata, not sources.
		var obj struct {
			ApprovedSources []string `json:"approved_sources"`
			Approved        []string `json:"approved"`
		}
		if err := json.Unmarshal([]byte(trimmed), &obj); err != nil {
			return p, fmt.Errorf("parse JSON policy: %w", err)
		}
		for _, s := range obj.ApprovedSources {
			p.add(s)
		}
		for _, s := range obj.Approved {
			p.add(s)
		}
	default:
		for _, ln := range strings.Split(content, "\n") {
			ln = strings.TrimSpace(ln)
			if ln == "" || strings.HasPrefix(ln, "#") {
				continue
			}
			p.add(ln)
		}
	}
	if len(p.Approved) == 0 {
		return p, fmt.Errorf("policy file contains no approved sources")
	}
	return p, nil
}

func (p *Policy) add(s string) {
	s = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(s), "."))
	if s != "" {
		p.Approved[s] = true
	}
}

// Allows reports whether name (hostname or IP, case-insensitive, optional
// trailing dot) is on the approved list.
func (p Policy) Allows(name string) bool {
	name = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(name), "."))
	return p.Approved[name]
}

// Names returns the approved entries in sorted order.
func (p Policy) Names() []string {
	out := make([]string, 0, len(p.Approved))
	for n := range p.Approved {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
