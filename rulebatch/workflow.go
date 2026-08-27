package rulebatch

import "ruleengine/rulepool"

type Batch struct { pool *rulepool.Pool }

func NewBatch(pool *rulepool.Pool) *Batch { return &Batch{pool: pool} }

func (b *Batch) Process(outcomes []error) (int, error) {
    succeeded := 0
    for _, outcome := range outcomes {
        session, err := b.pool.Acquire()
        if err != nil { return succeeded, err }
        success := outcome == nil
        defer session.Close(success)
        if success { succeeded++ }
    }
    return succeeded, nil
}
