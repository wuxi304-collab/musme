package fidelity

import (
	"context"
	"runtime"
	"sync"
)

type ScanEvent struct {
	Path   string
	Index  int
	Total  int
	Report Report
	Err    error
}

type Scanner struct {
	inner  AudioAnalyzer
	mu     sync.Mutex
	paused bool
	resume chan struct{}
}

func NewScanner(inner AudioAnalyzer) *Scanner {
	return &Scanner{inner: inner}
}

func (s *Scanner) SetPaused(paused bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.paused == paused {
		return
	}
	s.paused = paused
	if paused {
		s.resume = make(chan struct{})
	} else if s.resume != nil {
		close(s.resume)
		s.resume = nil
	}
}

func (s *Scanner) wait(ctx context.Context) error {
	s.mu.Lock()
	if !s.paused {
		s.mu.Unlock()
		return nil
	}
	resume := s.resume
	s.mu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-resume:
		return nil
	}
}

func (s *Scanner) Scan(ctx context.Context, paths []string, emit func(ScanEvent)) error {
	for index, path := range paths {
		if err := s.wait(ctx); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		report, err := s.inner.Analyze(ctx, path, func(Progress) {
			if s.wait(ctx) != nil {
				return
			}
			runtime.Gosched()
		})
		if emit != nil {
			emit(ScanEvent{Path: path, Index: index, Total: len(paths), Report: report, Err: err})
		}
		if err != nil {
			return err
		}
	}
	return nil
}
