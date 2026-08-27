package actionpool

import "errors"

var ErrCapacity = errors.New("session capacity exhausted")

type Pool struct { max, open, committed int }
type Session struct { pool *Pool; closed bool }

func NewPool(max int) *Pool { return &Pool{max: max} }

func (p *Pool) Acquire() (*Session, error) {
    if p.open >= p.max { return nil, ErrCapacity }
    p.open++
    return &Session{pool: p}, nil
}

func (s *Session) Close(success bool) {
    if s.closed { return }
    s.closed = true
    s.pool.open--
    // 只有成功的会话才计入 committed；失败会话仅释放占用的容量。
    if success {
        s.pool.committed++
    }
}

func (p *Pool) Open() int { return p.open }
func (p *Pool) Committed() int { return p.committed }
