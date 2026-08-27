package rulesetevaluate

import (
    "context"
    "ruleengine/evaluateprobe"
)

type Runner struct { probe *evaluateprobe.Probe }

func NewRunner(probe *evaluateprobe.Probe) *Runner { return &Runner{probe: probe} }

func (r *Runner) Execute(ctx context.Context) error {
    var last error
    for attempt := 0; attempt < 3; attempt++ {
        err := r.probe.Fetch(context.Background())
        if err == nil { return nil }
        last = err
    }
    return last
}
