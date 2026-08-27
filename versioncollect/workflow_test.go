package versioncollect_test

import (
    "context"
    "errors"
    "testing"
    "time"
    "ruleengine/versionstream"
    "ruleengine/versioncollect"
)

func Test008VersioncollectLifecycle(t *testing.T) {
    ctx, cancel := context.WithTimeout(context.Background(), 180*time.Millisecond)
    defer cancel()
    type result struct { items []string; err error }
    done := make(chan result, 1)
    go func() {
        items, err := versioncollect.Collect(ctx, []string{"case-008-one", "case-008-two", "case-008-three"}, 1)
        done <- result{items: items, err: err}
    }()
    select {
    case got := <-done:
        if !errors.Is(got.err, versionstream.ErrSource) { t.Errorf("版本流汇集应返回来源错误，实际 %v", got.err) }
        if len(got.items) != 1 { t.Errorf("版本流汇集应保留一条已收结果，实际 %d", len(got.items)) }
    case <-time.After(240 * time.Millisecond):
        t.Fatalf("版本流汇集来源失败后没有在超时边界内结束")
    }
}
