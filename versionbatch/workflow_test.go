package versionbatch_test

import (
    "errors"
    "testing"
    "ruleengine/versionpool"
    "ruleengine/versionbatch"
)

func Test029VersionbatchLifecycle(t *testing.T) {
    pool := versionpool.NewPool(2)
    batch := versionbatch.NewBatch(pool)
    succeeded, err := batch.Process([]error{nil, errors.New("case-029-rejected"), nil})
    if err != nil { t.Errorf("版本批量归档不应耗尽会话资源，实际 %v", err) }
    if succeeded != 2 { t.Errorf("版本批量归档成功数应为 2，实际 %d", succeeded) }
    if pool.Committed() != 2 { t.Errorf("版本批量归档提交数应排除失败项，实际 %d", pool.Committed()) }
    if pool.Open() != 0 { t.Errorf("版本批量归档结束后未释放会话，剩余 %d", pool.Open()) }
}
