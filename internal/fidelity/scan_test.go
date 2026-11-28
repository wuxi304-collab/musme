package fidelity

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// A paused scan must stop at analysis progress and remain cancellable.
func TestScannerPauseAndCancel(t *testing.T) {
	path := writeTestWAV(t, 16, 480000, func(i int) int32 { return int32(i % 30000) })
	progressReached := make(chan struct{})
	var progressOnce sync.Once
	inner := AudioAnalyzerFunc(func(ctx context.Context, path string, progress ProgressFunc) (Report, error) {
		return AnalyzeFile(ctx, path, func(value Progress) {
			progressOnce.Do(func() { close(progressReached) })
			progress(value)
		})
	})
	scanner := NewScanner(inner)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- scanner.Scan(ctx, []string{path}, nil) }()
	<-progressReached
	scanner.SetPaused(true)
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("scan error=%v, want cancellation", err)
	}
	scanner.SetPaused(false)
	if err := scanner.wait(context.Background()); err != nil {
		t.Fatalf("resume gate: %v", err)
	}
	if err := scanner.Scan(context.Background(), []string{path}, nil); err != nil {
		t.Fatal(err)
	}
}

// Pause must gate items even when the analyzer emits no progress callbacks.
func TestScannerPauseBlocksProgresslessItems(t *testing.T) {
	called := make(chan struct{}, 1)
	inner := AudioAnalyzerFunc(func(ctx context.Context, path string, progress ProgressFunc) (Report, error) {
		called <- struct{}{}
		return Report{Status: Clean}, nil
	})
	scanner := NewScanner(inner)
	scanner.SetPaused(true)
	done := make(chan error, 1)
	go func() { done <- scanner.Scan(context.Background(), []string{"track.flac"}, nil) }()
	select {
	case <-called:
		scanner.SetPaused(false)
		<-done
		t.Fatal("paused scanner analyzed a progressless item")
	case <-time.After(50 * time.Millisecond):
	}
	scanner.SetPaused(false)
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("scanner did not resume")
	}
}

// Resume must restart an interrupted item and still complete subsequent items.
func TestScannerResumeFromItemBoundary(t *testing.T) {
	path := writeTestWAV(t, 16, 2000, func(i int) int32 { return int32(i) })
	scanner := NewScanner(New())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := scanner.Scan(ctx, []string{path}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("scan error=%v, want cancellation", err)
	}
	var paths []string
	if err := scanner.Scan(context.Background(), []string{path, path}, func(event ScanEvent) {
		paths = append(paths, event.Path)
	}); err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("completed %d items, want 2", len(paths))
	}
}
