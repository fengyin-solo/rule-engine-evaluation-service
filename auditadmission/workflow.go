package auditadmission

import "ruleengine/auditfilter"

type Coordinator struct { gate auditfilter.Gate; labels map[string]string }

func NewCoordinator(enabled bool) *Coordinator {
    return &Coordinator{gate: auditfilter.NewGate(enabled), labels: make(map[string]string)}
}

func (c *Coordinator) Apply(key string) error {
    if err := c.gate.Allow(key); err != nil { return err }
    c.labels[key] = "active"
    return nil
}

func (c *Coordinator) Label(key string) string { return c.labels[key] }
