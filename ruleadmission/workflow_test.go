package ruleadmission_test

import (
    "testing"
    "ruleengine/ruleadmission"
)

func Test016RuleadmissionLifecycle(t *testing.T) {
    coordinator := ruleadmission.NewCoordinator(false)
    var applyErr error
    var panicValue any
    func() { defer func() { panicValue = recover() }(); applyErr = coordinator.Apply("case-016") }()
    if panicValue != nil { t.Errorf("规则准入缺省路径不应 panic，实际 %v", panicValue) }
    if applyErr != nil { t.Errorf("规则准入缺省路径应成功，实际 %v", applyErr) }
    if coordinator.Label("case-016") != "active" { t.Errorf("规则准入缺省路径应保存 active 标签") }
}
