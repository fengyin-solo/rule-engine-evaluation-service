package publishdispatch_test

import (
    "errors"
    "testing"
    "ruleengine/publishtransport"
    "ruleengine/publishdispatch"
)

func Test011PublishdispatchLifecycle(t *testing.T) {
    gateway := publishtransport.NewGateway(publishtransport.ErrRejected, nil)
    coordinator := publishdispatch.NewCoordinator(gateway)
    err := coordinator.Run("case-011")
    if !errors.Is(err, publishtransport.ErrRejected) { t.Errorf("发布派发应保留拒绝错误，实际 %v", err) }
    if gateway.Calls() != 1 { t.Errorf("发布派发遇到拒绝后调用次数应为 1，实际 %d", gateway.Calls()) }
    if coordinator.Committed() != 0 { t.Errorf("发布派发被拒后提交数应为 0，实际 %d", coordinator.Committed()) }
}
