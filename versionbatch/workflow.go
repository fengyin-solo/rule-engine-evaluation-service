package versionbatch

import "ruleengine/versionpool"

type Batch struct { pool *versionpool.Pool }

func NewBatch(pool *versionpool.Pool) *Batch { return &Batch{pool: pool} }

func (b *Batch) Process(outcomes []error) (int, error) {
    succeeded := 0
    for _, outcome := range outcomes {
        session, err := b.pool.Acquire()
        if err != nil { return succeeded, err }
        success := outcome == nil
        // 归档会话应及时归还：在循环内立即关闭，避免随批次规模累积导致容量耗尽。
        session.Close(success)
        if success { succeeded++ }
    }
    return succeeded, nil
}
