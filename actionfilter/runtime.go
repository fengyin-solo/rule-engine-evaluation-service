package actionfilter

import "errors"

// Gate guards action registration behind an admission check.
type Gate interface { Allow(string) error }

// ruleGate rejects a single configured value and admits everything else.
type ruleGate struct { blocked string }

// NewGate returns the gate used for action admission. When additional
// checks are disabled a default gate that admits every value is returned;
// when enabled, the gate rejects the configured blocked value.
func NewGate(enabled bool) Gate {
    if !enabled {
        return defaultGate{}
    }
    return &ruleGate{blocked: "blocked"}
}

func (g *ruleGate) Allow(value string) error {
    if g.blocked == value { return errors.New("value blocked") }
    return nil
}

// defaultGate admits every value so that action registration completes even
// when no additional checks are configured. It accepts empty, ordinary and
// blocked names alike, on every call.
type defaultGate struct{}

func (defaultGate) Allow(string) error { return nil }
