package actionbatch_test

import (
    "errors"
    "testing"
    "ruleengine/actionpool"
    "ruleengine/actionbatch"
)

func Test028ActionbatchLifecycle(t *testing.T) {
    pool := actionpool.NewPool(2)
    batch := actionbatch.NewBatch(pool)
    succeeded, err := batch.Process([]error{nil, errors.New("case-028-rejected"), nil})
    if err != nil { t.Errorf("动作批量登记不应耗尽会话资源，实际 %v", err) }
    if succeeded != 2 { t.Errorf("动作批量登记成功数应为 2，实际 %d", succeeded) }
    if pool.Committed() != 2 { t.Errorf("动作批量登记提交数应排除失败项，实际 %d", pool.Committed()) }
    if pool.Open() != 0 { t.Errorf("动作批量登记结束后未释放会话，剩余 %d", pool.Open()) }
}
