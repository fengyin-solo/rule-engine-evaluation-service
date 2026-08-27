package conditionadmission_test

import (
    "testing"
    "ruleengine/conditionadmission"
    "ruleengine/conditionfilter"
)

func conditionAllow(gate conditionfilter.Gate, name string) (err error, panicValue any) {
    defer func() { panicValue = recover() }()
    err = gate.Allow(name)
    return err, nil
}

func Test018ConditionadmissionLifecycle(t *testing.T) {
    coordinator := conditionadmission.NewCoordinator(false)
    var applyErr error
    var panicValue any
    func() { defer func() { panicValue = recover() }(); applyErr = coordinator.Apply("case-018") }()
    if panicValue != nil { t.Errorf("条件准入缺省路径不应 panic，实际 %v", panicValue) }
    if applyErr != nil { t.Errorf("条件准入缺省路径应成功，实际 %v", applyErr) }
    if coordinator.Label("case-018") != "active" { t.Errorf("条件准入缺省路径应保存 active 标签") }
    defaultGate := conditionfilter.NewGate(false)
    for _, name := range []string{"", "case-018", "blocked"} {
        if defaultGate == nil { t.Errorf("条件准入默认检查器不应为空") }
        err, panicValue := conditionAllow(defaultGate, name)
        if panicValue != nil { t.Errorf("条件准入默认检查器不应 panic，名称 %q 实际 %v", name, panicValue) }
        if err != nil { t.Errorf("条件准入默认检查器应接受名称 %q，实际 %v", name, err) }
    }
    enabledGate := conditionfilter.NewGate(true)
    if err := enabledGate.Allow("blocked"); err == nil { t.Errorf("条件准入启用检查时应拒绝 blocked 名称") }
}
