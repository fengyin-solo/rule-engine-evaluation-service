package rulesetevaluate_test

import (
    "context"
    "errors"
    "testing"
    "time"
    "ruleengine/evaluateprobe"
    "ruleengine/rulesetevaluate"
)

func Test002RulesetevaluateLifecycle(t *testing.T) {
    probe := evaluateprobe.NewProbe(120 * time.Millisecond)
    runner := rulesetevaluate.NewRunner(probe)
    ctx, cancel := context.WithCancel(context.Background())
    cancel()
    started := time.Now()
    err := runner.Execute(ctx)
    elapsed := time.Since(started)
    if !errors.Is(err, context.Canceled) { t.Errorf("规则集求值取消后应返回 context.Canceled，实际 %v", err) }
    if elapsed > 60*time.Millisecond { t.Errorf("规则集求值取消后仍等待下游，耗时 %s", elapsed) }
    if probe.Calls() != 1 { t.Errorf("规则集求值取消后下游调用次数应为 1，实际 %d", probe.Calls()) }
}
