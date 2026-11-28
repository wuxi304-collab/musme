package fidelity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// A completed report must survive a new cache instance without another decode.
func TestFileCachePersistsCompletedReports(t *testing.T) {
	path := writeTestWAV(t, 16, 1000, func(i int) int32 { return int32(i) })
	cachePath := filepath.Join(t.TempDir(), "analysis.json")
	calls := 0
	inner := AudioAnalyzerFunc(func(ctx context.Context, path string, progress ProgressFunc) (Report, error) {
		calls++
		return AnalyzeFile(ctx, path, progress)
	})
	firstCache, err := WithFileCache(inner, cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := firstCache.Analyze(context.Background(), path, nil); err != nil {
		t.Fatal(err)
	}
	secondCache, err := WithFileCache(inner, cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := secondCache.Analyze(context.Background(), path, nil); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("inner calls=%d, want 1", calls)
	}
}

// Replacing file bytes must invalidate a persisted entry even with identical metadata.
func TestFileCacheRejectsSameMetadataReplacement(t *testing.T) {
	path := writeTestWAV(t, 16, 1000, func(i int) int32 { return int32(i) })
	cachePath := filepath.Join(t.TempDir(), "analysis.json")
	inner := AudioAnalyzerFunc(func(ctx context.Context, path string, progress ProgressFunc) (Report, error) {
		return AnalyzeFile(ctx, path, progress)
	})
	cache, err := WithFileCache(inner, cachePath)
	if err != nil {
		t.Fatal(err)
	}
	first, err := cache.Analyze(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteAt([]byte{1, 0}, 44); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	second, err := cache.Analyze(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if first.SHA256 == second.SHA256 || first.PCMHash == second.PCMHash {
		t.Fatal("cache returned a stale report after content replacement")
	}
}

// A file replaced between cache hashing and decoding must not poison the old content key.
func TestCachesRejectReportForDifferentBytes(t *testing.T) {
	for _, kind := range []string{"memory", "file"} {
		t.Run(kind, func(t *testing.T) {
			original := mustTestWAV(t, 16, 1000, func(i int) int32 { return int32(i) })
			replacement := mustTestWAV(t, 16, 1000, func(i int) int32 { return int32(-i) })
			path := filepath.Join(t.TempDir(), "track.wav")
			if err := os.WriteFile(path, original, 0o600); err != nil {
				t.Fatal(err)
			}
			calls := 0
			inner := AudioAnalyzerFunc(func(ctx context.Context, path string, progress ProgressFunc) (Report, error) {
				calls++
				if calls == 1 {
					if err := os.WriteFile(path, replacement, 0o600); err != nil {
						t.Fatal(err)
					}
				}
				return AnalyzeFile(ctx, path, progress)
			})
			var cache AudioAnalyzer
			if kind == "memory" {
				cache = WithMemoryCache(inner)
			} else {
				var err error
				cache, err = WithFileCache(inner, filepath.Join(t.TempDir(), "analysis.json"))
				if err != nil {
					t.Fatal(err)
				}
			}
			if _, err := cache.Analyze(context.Background(), path, nil); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, original, 0o600); err != nil {
				t.Fatal(err)
			}
			second, err := cache.Analyze(context.Background(), path, nil)
			if err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(original)
			if calls != 2 || second.SHA256 != hex.EncodeToString(sum[:]) {
				t.Fatalf("poisoned cache: calls=%d sha=%s", calls, second.SHA256)
			}
			if _, err := cache.Analyze(context.Background(), path, nil); err != nil {
				t.Fatal(err)
			}
			if calls != 2 {
				t.Fatalf("correct report was not cached: calls=%d", calls)
			}
		})
	}
}

// A corrupted result must not be persisted as a permanent answer for replaceable bytes.
func TestFileCacheDoesNotPersistCorruptedReports(t *testing.T) {
	valid := mustTestWAV(t, 16, 1000, func(i int) int32 { return int32(i) })
	path := filepath.Join(t.TempDir(), "track.wav")
	if err := os.WriteFile(path, valid[:100], 0o600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	inner := AudioAnalyzerFunc(func(ctx context.Context, path string, progress ProgressFunc) (Report, error) {
		calls++
		return AnalyzeFile(ctx, path, progress)
	})
	cache, err := WithFileCache(inner, filepath.Join(t.TempDir(), "analysis.json"))
	if err != nil {
		t.Fatal(err)
	}
	first, err := cache.Analyze(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if first.Status != Corrupted {
		t.Fatalf("truncated input status=%s", first.Status)
	}
	if err := os.WriteFile(path, valid, 0o600); err != nil {
		t.Fatal(err)
	}
	second, err := cache.Analyze(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || second.Status != Clean {
		t.Fatalf("corrupted report was cached: calls=%d status=%s", calls, second.Status)
	}
}

// Syntactically valid but incomplete cache entries must be decoded again.
func TestFileCacheRejectsIncompleteReports(t *testing.T) {
	path := writeTestWAV(t, 16, 1000, func(i int) int32 { return int32(i) })
	cachePath := filepath.Join(t.TempDir(), "analysis.json")
	calls := 0
	inner := AudioAnalyzerFunc(func(ctx context.Context, path string, progress ProgressFunc) (Report, error) {
		calls++
		return AnalyzeFile(ctx, path, progress)
	})
	cache, err := WithFileCache(inner, cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Analyze(context.Background(), path, nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	var entries map[string]Report
	if err := json.Unmarshal(data, &entries); err != nil {
		t.Fatal(err)
	}
	for key, report := range entries {
		report.PCMHash = ""
		entries[key] = report
	}
	data, err = json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cachePath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	cache, err = WithFileCache(inner, cachePath)
	if err != nil {
		t.Fatal(err)
	}
	report, err := cache.Analyze(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || report.PCMHash == "" {
		t.Fatalf("incomplete cache entry accepted: calls=%d", calls)
	}
}

// A damaged cache must fail visibly rather than silently discarding all entries.
func TestFileCacheRejectsMalformedData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "analysis.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := WithFileCache(New(), path); err == nil {
		t.Fatal("malformed cache was accepted")
	}
}
