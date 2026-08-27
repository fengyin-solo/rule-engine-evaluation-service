package importdispatch_test

import (
    "errors"
    "testing"
    "ruleengine/importtransport"
    "ruleengine/importdispatch"
)

func Test015ImportdispatchLifecycle(t *testing.T) {
    gateway := importtransport.NewGateway(importtransport.ErrRejected, nil)
    coordinator := importdispatch.NewCoordinator(gateway)
    err := coordinator.Run("case-015")
    if !errors.Is(err, importtransport.ErrRejected) { t.Errorf("导入派发应保留拒绝错误，实际 %v", err) }
    if gateway.Calls() != 1 { t.Errorf("导入派发遇到拒绝后调用次数应为 1，实际 %d", gateway.Calls()) }
    if coordinator.Committed() != 0 { t.Errorf("导入派发被拒后提交数应为 0，实际 %d", coordinator.Committed()) }
}
