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
        // Release the session at the end of each iteration so the next rule
        // can acquire one; deferring here would pile up sessions until return
        // and exhaust the pool mid-batch.
        session.Close(success)
        if success { succeeded++ }
    }
    return succeeded, nil
}
