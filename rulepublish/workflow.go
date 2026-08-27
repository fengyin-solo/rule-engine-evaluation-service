package rulepublish

import (
    "context"
    "ruleengine/publishprobe"
)

type Runner struct { probe *publishprobe.Probe }

func NewRunner(probe *publishprobe.Probe) *Runner { return &Runner{probe: probe} }

func (r *Runner) Execute(ctx context.Context) error {
    var last error
    for attempt := 0; attempt < 3; attempt++ {
        err := r.probe.Fetch(context.Background())
        if err == nil { return nil }
        last = err
    }
    return last
}
