package conditionpool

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
    // 只有成功的条件才计入提交数；失败项不得提交。
    if success {
        s.pool.committed++
    }
    // 无论成败，单个条件结束即归还资源。
    s.pool.open--
}

func (p *Pool) Open() int { return p.open }
func (p *Pool) Committed() int { return p.committed }
