package actionadmission_test

import (
    "testing"
    "ruleengine/actionadmission"
    "ruleengine/actionfilter"
)

func actionAllow(gate actionfilter.Gate, name string) (err error, panicValue any) {
    defer func() { panicValue = recover() }()
    err = gate.Allow(name)
    return err, nil
}

func Test017ActionadmissionLifecycle(t *testing.T) {
    coordinator := actionadmission.NewCoordinator(false)
    var applyErr error
    var panicValue any
    func() { defer func() { panicValue = recover() }(); applyErr = coordinator.Apply("case-017") }()
    if panicValue != nil { t.Errorf("动作准入缺省路径不应 panic，实际 %v", panicValue) }
    if applyErr != nil { t.Errorf("动作准入缺省路径应成功，实际 %v", applyErr) }
    if coordinator.Label("case-017") != "active" { t.Errorf("动作准入缺省路径应保存 active 标签") }
    defaultGate := actionfilter.NewGate(false)
    for _, name := range []string{"", "case-017", "blocked"} {
        if defaultGate == nil { t.Errorf("动作准入默认检查器不应为空") }
        err, panicValue := actionAllow(defaultGate, name)
        if panicValue != nil { t.Errorf("动作准入默认检查器不应 panic，名称 %q 实际 %v", name, panicValue) }
        if err != nil { t.Errorf("动作准入默认检查器应接受名称 %q，实际 %v", name, err) }
    }
    enabledGate := actionfilter.NewGate(true)
    if err := enabledGate.Allow("blocked"); err == nil { t.Errorf("动作准入启用检查时应拒绝 blocked 名称") }
}
