package rollbackdispatch_test

import (
    "errors"
    "testing"
    "ruleengine/rollbacktransport"
    "ruleengine/rollbackdispatch"
)

func Test013RollbackdispatchLifecycle(t *testing.T) {
    gateway := rollbacktransport.NewGateway(rollbacktransport.ErrRejected, nil)
    coordinator := rollbackdispatch.NewCoordinator(gateway)
    err := coordinator.Run("case-013")
    if !errors.Is(err, rollbacktransport.ErrRejected) { t.Errorf("回滚派发应保留拒绝错误，实际 %v", err) }
    if gateway.Calls() != 1 { t.Errorf("回滚派发遇到拒绝后调用次数应为 1，实际 %d", gateway.Calls()) }
    if coordinator.Committed() != 0 { t.Errorf("回滚派发被拒后提交数应为 0，实际 %d", coordinator.Committed()) }
}
