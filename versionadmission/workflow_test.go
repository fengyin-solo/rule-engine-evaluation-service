package versionadmission_test

import (
    "testing"
    "ruleengine/versionadmission"
)

func Test019VersionadmissionLifecycle(t *testing.T) {
    coordinator := versionadmission.NewCoordinator(false)
    var applyErr error
    var panicValue any
    func() { defer func() { panicValue = recover() }(); applyErr = coordinator.Apply("case-019") }()
    if panicValue != nil { t.Errorf("版本准入缺省路径不应 panic，实际 %v", panicValue) }
    if applyErr != nil { t.Errorf("版本准入缺省路径应成功，实际 %v", applyErr) }
    if coordinator.Label("case-019") != "active" { t.Errorf("版本准入缺省路径应保存 active 标签") }
}
