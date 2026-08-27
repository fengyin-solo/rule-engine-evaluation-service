package auditbatch_test

import (
    "errors"
    "testing"
    "ruleengine/auditpool"
    "ruleengine/auditbatch"
)

func Test030AuditbatchLifecycle(t *testing.T) {
    pool := auditpool.NewPool(2)
    batch := auditbatch.NewBatch(pool)
    succeeded, err := batch.Process([]error{nil, errors.New("case-030-rejected"), nil})
    if err != nil { t.Errorf("审计批量写入不应耗尽会话资源，实际 %v", err) }
    if succeeded != 2 { t.Errorf("审计批量写入成功数应为 2，实际 %d", succeeded) }
    if pool.Committed() != 2 { t.Errorf("审计批量写入提交数应排除失败项，实际 %d", pool.Committed()) }
    if pool.Open() != 0 { t.Errorf("审计批量写入结束后未释放会话，剩余 %d", pool.Open()) }
}
