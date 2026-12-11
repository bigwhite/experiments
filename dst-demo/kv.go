package kv

import (
	"time"

	"github.com/prince776/go-dst-kit/dst"
)

type Store struct {
	w    *dst.World
	mu   dst.Mutex
	vals map[string]string
	vers map[string]int
}

func NewStore(w *dst.World) *Store {
	return &Store{
		w:    w,
		vals: make(map[string]string),
		vers: make(map[string]int),
	}
}

func (s *Store) Put(key, val string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	v := s.vers[key] + 1

	// 模拟一次写入所需的时间
	s.w.Sleep(time.Millisecond)

	s.vals[key] = val
	s.vers[key] = v

	return v
}
