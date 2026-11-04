package httpapi

import "sync"

// savedResult is the report written for one quiz in this process.
type savedResult struct {
	Path    string
	Partial bool
}

// resultLog maps quiz id -> report, so stopping twice is a no-op (D-42).
type resultLog struct {
	mu sync.Mutex
	m  map[int]savedResult
}

func newResultLog() *resultLog { return &resultLog{m: make(map[int]savedResult)} }

func (l *resultLog) get(id int) (savedResult, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	res, ok := l.m[id]
	return res, ok
}

func (l *resultLog) set(id int, res savedResult) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.m[id] = res
}

func (l *resultLog) clear(id int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.m, id)
}
