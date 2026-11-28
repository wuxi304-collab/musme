package fidelity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type fileCache struct {
	inner AudioAnalyzer
	path  string
	mu    sync.Mutex
	items map[string]Report
}

func WithFileCache(inner AudioAnalyzer, path string) (AudioAnalyzer, error) {
	cache := &fileCache{inner: inner, path: path, items: make(map[string]Report)}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil && len(data) != 0 {
		if err := json.Unmarshal(data, &cache.items); err != nil {
			return nil, fmt.Errorf("fidelity: invalid analysis cache: %w", err)
		}
		if cache.items == nil {
			cache.items = make(map[string]Report)
		}
	}
	return cache, nil
}

func validCachedReport(report Report, path, digest string) bool {
	return report.AnalyzerVersion == version &&
		report.SHA256 == digest &&
		filepath.Clean(report.Path) == filepath.Clean(path) &&
		(report.Status == Clean || report.Status == Suspect) &&
		report.Integrity == "DECODED_TO_END" &&
		report.Size > 0 && report.SampleRate > 0 && report.Channels > 0 && report.NominalBits > 0 &&
		report.PCMHash != "" && report.Findings != nil
}

func (c *fileCache) Analyze(ctx context.Context, path string, progress ProgressFunc) (Report, error) {
	digest, err := hashFileProgress(ctx, path, func(done int64) {
		if progress != nil {
			progress(Progress{BytesDone: done})
		}
	})
	if err != nil {
		return Report{}, err
	}
	key := fmt.Sprintf("%s\n%s\n%s", filepath.Clean(path), digest, version)
	c.mu.Lock()
	report, ok := c.items[key]
	c.mu.Unlock()
	if ok && validCachedReport(report, path, digest) {
		return report, nil
	}
	report, err = c.inner.Analyze(ctx, path, progress)
	if err != nil || report.SHA256 != digest || report.Status != Clean && report.Status != Suspect {
		return report, err
	}
	c.mu.Lock()
	c.items[key] = report
	err = c.saveLocked()
	c.mu.Unlock()
	if err != nil {
		return Report{}, err
	}
	return report, nil
}

func (c *fileCache) saveLocked() error {
	data, err := json.Marshal(c.items)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o700); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(c.path), ".fidelity-cache-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), c.path)
}
