package conditionbatch_test

import (
    "errors"
    "testing"
    "ruleengine/conditionpool"
    "ruleengine/conditionbatch"
)

func Test027ConditionbatchLifecycle(t *testing.T) {
    pool := conditionpool.NewPool(2)
    batch := conditionbatch.NewBatch(pool)
    succeeded, err := batch.Process([]error{nil, errors.New("case-027-rejected"), nil})
    if err != nil { t.Errorf("条件批量加载不应耗尽会话资源，实际 %v", err) }
    if succeeded != 2 { t.Errorf("条件批量加载成功数应为 2，实际 %d", succeeded) }
    if pool.Committed() != 2 { t.Errorf("条件批量加载提交数应排除失败项，实际 %d", pool.Committed()) }
    if pool.Open() != 0 { t.Errorf("条件批量加载结束后未释放会话，剩余 %d", pool.Open()) }
}
