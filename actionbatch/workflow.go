package actionbatch

import "ruleengine/actionpool"

type Batch struct{ pool *actionpool.Pool }

func NewBatch(pool *actionpool.Pool) *Batch { return &Batch{pool: pool} }

// Process 将每个动作结果登记为一次会话：成功则计入成功数并提交，
// 失败仅释放会话容量，不占用后续动作的会话名额。
// 会话在每次迭代结束时立即释放，避免提前返回造成容量泄漏。
func (b *Batch) Process(outcomes []error) (int, error) {
    succeeded := 0
    for _, outcome := range outcomes {
        session, err := b.pool.Acquire()
        if err != nil {
            return succeeded, err
        }
        success := outcome == nil
        if success {
            succeeded++
        }
        session.Close(success)
    }
    return succeeded, nil
}
