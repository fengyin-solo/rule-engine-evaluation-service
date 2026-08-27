package rulebatch_test

import (
    "errors"
    "testing"
    "ruleengine/rulepool"
    "ruleengine/rulebatch"
)

func Test026RulebatchLifecycle(t *testing.T) {
    pool := rulepool.NewPool(2)
    batch := rulebatch.NewBatch(pool)
    succeeded, err := batch.Process([]error{nil, errors.New("case-026-rejected"), nil})
    if err != nil { t.Errorf("规则批量发布不应耗尽会话资源，实际 %v", err) }
    if succeeded != 2 { t.Errorf("规则批量发布成功数应为 2，实际 %d", succeeded) }
    if pool.Committed() != 2 { t.Errorf("规则批量发布提交数应排除失败项，实际 %d", pool.Committed()) }
    if pool.Open() != 0 { t.Errorf("规则批量发布结束后未释放会话，剩余 %d", pool.Open()) }
}
