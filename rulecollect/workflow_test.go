package rulecollect_test

import (
    "context"
    "errors"
    "testing"
    "time"
    "ruleengine/rulestream"
    "ruleengine/rulecollect"
)

func Test010RulecollectLifecycle(t *testing.T) {
    ctx, cancel := context.WithTimeout(context.Background(), 180*time.Millisecond)
    defer cancel()
    type result struct { items []string; err error }
    done := make(chan result, 1)
    go func() {
        items, err := rulecollect.Collect(ctx, []string{"case-010-one", "case-010-two", "case-010-three"}, 1)
        done <- result{items: items, err: err}
    }()
    select {
    case got := <-done:
        if !errors.Is(got.err, rulestream.ErrSource) { t.Errorf("规则流汇集应返回来源错误，实际 %v", got.err) }
        if len(got.items) != 1 { t.Errorf("规则流汇集应保留一条已收结果，实际 %d", len(got.items)) }
    case <-time.After(240 * time.Millisecond):
        t.Fatalf("规则流汇集来源失败后没有在超时边界内结束")
    }
}
