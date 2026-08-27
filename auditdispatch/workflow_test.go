package auditdispatch_test

import (
    "errors"
    "testing"
    "ruleengine/audittransport"
    "ruleengine/auditdispatch"
)

func Test014AuditdispatchLifecycle(t *testing.T) {
    gateway := audittransport.NewGateway(audittransport.ErrRejected, nil)
    coordinator := auditdispatch.NewCoordinator(gateway)
    err := coordinator.Run("case-014")
    if !errors.Is(err, audittransport.ErrRejected) { t.Errorf("审计派发应保留拒绝错误，实际 %v", err) }
    if gateway.Calls() != 1 { t.Errorf("审计派发遇到拒绝后调用次数应为 1，实际 %d", gateway.Calls()) }
    if coordinator.Committed() != 0 { t.Errorf("审计派发被拒后提交数应为 0，实际 %d", coordinator.Committed()) }
}
