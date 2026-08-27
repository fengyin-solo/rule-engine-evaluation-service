package auditbatch

import "ruleengine/auditpool"

type Batch struct { pool *auditpool.Pool }

func NewBatch(pool *auditpool.Pool) *Batch { return &Batch{pool: pool} }

func (b *Batch) Process(outcomes []error) (int, error) {
    succeeded := 0
    for _, outcome := range outcomes {
        session, err := b.pool.Acquire()
        if err != nil { return succeeded, err }
        success := outcome == nil
        // Release immediately rather than via defer: a loop-scoped defer holds
        // every session open until Process returns, exhausting the pool so
        // later outcomes never acquire a slot.
        session.Close(success)
        if success { succeeded++ }
    }
    return succeeded, nil
}
