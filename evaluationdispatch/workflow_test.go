package evaluationdispatch_test

import (
    "errors"
    "testing"
    "ruleengine/evaluationtransport"
    "ruleengine/evaluationdispatch"
)

func Test012EvaluationdispatchLifecycle(t *testing.T) {
    gateway := evaluationtransport.NewGateway(evaluationtransport.ErrRejected, nil)
    coordinator := evaluationdispatch.NewCoordinator(gateway)
    err := coordinator.Run("case-012")
    if !errors.Is(err, evaluationtransport.ErrRejected) { t.Errorf("求值派发应保留拒绝错误，实际 %v", err) }
    if gateway.Calls() != 1 { t.Errorf("求值派发遇到拒绝后调用次数应为 1，实际 %d", gateway.Calls()) }
    if coordinator.Committed() != 0 { t.Errorf("求值派发被拒后提交数应为 0，实际 %d", coordinator.Committed()) }
}
