package auditadmission_test

import (
    "testing"
    "ruleengine/auditadmission"
    "ruleengine/auditfilter"
)

func auditAllow(gate auditfilter.Gate, name string) (err error, panicValue any) {
    defer func() { panicValue = recover() }()
    err = gate.Allow(name)
    return err, nil
}

func Test020AuditadmissionLifecycle(t *testing.T) {
    coordinator := auditadmission.NewCoordinator(false)
    var applyErr error
    var panicValue any
    func() { defer func() { panicValue = recover() }(); applyErr = coordinator.Apply("case-020") }()
    if panicValue != nil { t.Errorf("审计准入缺省路径不应 panic，实际 %v", panicValue) }
    if applyErr != nil { t.Errorf("审计准入缺省路径应成功，实际 %v", applyErr) }
    if coordinator.Label("case-020") != "active" { t.Errorf("审计准入缺省路径应保存 active 标签") }
    defaultGate := auditfilter.NewGate(false)
    for _, name := range []string{"", "case-020", "blocked"} {
        if defaultGate == nil { t.Errorf("审计准入默认检查器不应为空") }
        err, panicValue := auditAllow(defaultGate, name)
        if panicValue != nil { t.Errorf("审计准入默认检查器不应 panic，名称 %q 实际 %v", name, panicValue) }
        if err != nil { t.Errorf("审计准入默认检查器应接受名称 %q，实际 %v", name, err) }
    }
    enabledGate := auditfilter.NewGate(true)
    if err := enabledGate.Allow("blocked"); err == nil { t.Errorf("审计准入启用检查时应拒绝 blocked 名称") }
}
