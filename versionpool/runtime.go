package versionpool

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
    // 仅成功归档的版本计入提交；被拒绝的版本只归还会话，不计入提交。
    if success {
        s.pool.committed++
    }
    s.pool.open--
}

func (p *Pool) Open() int { return p.open }
func (p *Pool) Committed() int { return p.committed }
