package actionbatch

import "ruleengine/actionpool"

type Batch struct { pool *actionpool.Pool }

func NewBatch(pool *actionpool.Pool) *Batch { return &Batch{pool: pool} }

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
