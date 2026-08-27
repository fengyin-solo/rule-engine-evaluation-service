package conditionfilter

import "errors"

type Gate interface { Allow(string) error }

// defaultGate is the no-op checker used when blocking is disabled.
// It must never be nil: it accepts empty, ordinary, and blocked names alike.
type defaultGate struct{}

func (defaultGate) Allow(string) error { return nil }

type ruleGate struct { blocked string }

func NewGate(enabled bool) Gate {
    if !enabled { return defaultGate{} }
    return &ruleGate{blocked: "blocked"}
}

func (g *ruleGate) Allow(value string) error {
    if g.blocked == value { return errors.New("value blocked") }
    return nil
}
