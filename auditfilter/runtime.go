package auditfilter

import "errors"

type Gate interface { Allow(string) error }
type ruleGate struct { blocked string }

// noopGate is the default checker used when no additional rule is configured:
// it accepts every value — empty, ordinary, and blocked names alike — so an
// audit event completes reception without an extra rule in place.
type noopGate struct{}

func (noopGate) Allow(string) error { return nil }

// NewGate returns the checker for the given configuration. When disabled (no
// additional rule), the default checker is a no-op that accepts all values;
// when enabled, values equal to "blocked" are rejected. Returning a concrete
// noopGate rather than a typed-nil pointer keeps the Gate interface truly
// non-nil, so callers can safely branch on (gate == nil).
func NewGate(enabled bool) Gate {
	if !enabled {
		return noopGate{}
	}
	return &ruleGate{blocked: "blocked"}
}

func (g *ruleGate) Allow(value string) error {
	if g.blocked == value { return errors.New("value blocked") }
	return nil
}
