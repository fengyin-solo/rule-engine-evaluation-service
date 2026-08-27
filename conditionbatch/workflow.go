package conditionbatch

import "ruleengine/conditionpool"

type Batch struct { pool *conditionpool.Pool }

func NewBatch(pool *conditionpool.Pool) *Batch { return &Batch{pool: pool} }

func (b *Batch) Process(outcomes []error) (int, error) {
    succeeded := 0
    for _, outcome := range outcomes {
        session, err := b.pool.Acquire()
        if err != nil { return succeeded, err }
        success := outcome == nil
        if success { succeeded++ }
        // 归还资源须在单个条件结束时立即进行，不得 defer 到整批结束，
        // 否则循环内 open 持续累加，后续条件会因池容量耗尽而失败。
        session.Close(success)
    }
    return succeeded, nil
}
