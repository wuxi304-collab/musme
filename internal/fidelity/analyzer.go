package fidelity

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	Clean        Status = "CLEAN"
	Suspect      Status = "SUSPECT"
	Inconclusive Status = "INCONCLUSIVE"
	Corrupted    Status = "CORRUPTED"
)

type Status string

type Certainty string

const (
	Verified      Certainty = "VERIFIED"
	Unknown       Certainty = "UNKNOWN"
	NotApplicable Certainty = "NOT_APPLICABLE"
)

type Finding struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type Report struct {
	Path                    string    `json:"path"`
	Size                    int64     `json:"size"`
	ModUnixNano             int64     `json:"mod_unix_nano"`
	SHA256                  string    `json:"sha256"`
	Status                  Status    `json:"status"`
	Encoding                string    `json:"encoding"`
	EncodingCertainty       Certainty `json:"encoding_certainty"`
	SampleRate              int       `json:"sample_rate"`
	Channels                int       `json:"channels"`
	NominalBits             int       `json:"nominal_bits"`
	NominalCertainty        Certainty `json:"nominal_bits_certainty"`
	EffectiveBits           *int      `json:"effective_bits,omitempty"`
	Frames                  uint64    `json:"frames"`
	DurationSeconds         float64   `json:"duration_seconds"`
	PCMHash                 string    `json:"pcm_hash,omitempty"`
	PCMHashAlgorithm        string    `json:"pcm_hash_algorithm,omitempty"`
	SamplePeakDBFS          *float64  `json:"sample_peak_dbfs,omitempty"`
	TruePeakDBFS            *float64  `json:"true_peak_dbfs,omitempty"`
	TruePeakMethod          string    `json:"true_peak_method,omitempty"`
	IntegratedLUFS          *float64  `json:"integrated_lufs,omitempty"`
	LoudnessRangeLU         *float64  `json:"loudness_range_lu,omitempty"`
	DynamicRangeDB          *float64  `json:"sample_dynamic_range_db,omitempty"`
	SpectralCutoffHz        *float64  `json:"spectral_rolloff_99_9_hz,omitempty"`
	UpsamplingSuspected     *bool     `json:"upsampling_suspected,omitempty"`
	LossyTranscodeSuspected *bool     `json:"lossy_transcode_suspected,omitempty"`
	ProvenanceCertainty     Certainty `json:"provenance_certainty"`
	ClippedSamples          uint64    `json:"clipped_samples"`
	BitFilled               *bool     `json:"bit_filled,omitempty"`
	Integrity               string    `json:"integrity"`
	FLACMD5                 string    `json:"flac_md5,omitempty"`
	FLACMD5Status           string    `json:"flac_md5_status,omitempty"`
	Findings                []Finding `json:"findings"`
	AnalyzerVersion         string    `json:"analyzer_version"`
	ElapsedMS               int64     `json:"elapsed_ms"`
}

type Progress struct {
	BytesDone  int64   `json:"bytes_done"`
	BytesTotal int64   `json:"bytes_total"`
	FramesDone uint64  `json:"frames_done"`
	Fraction   float64 `json:"fraction"`
}

type ProgressFunc func(Progress)

type AudioAnalyzer interface {
	Analyze(ctx context.Context, path string, progress ProgressFunc) (Report, error)
}

type analyzer struct{}

func New() AudioAnalyzer { return analyzer{} }

func Version() string { return version }

const version = "0.1.0-r3.4"

const truePeakMethod = "4x-49tap-hann-sinc-polyphase-libebur128-algorithm"

type source struct {
	path      string
	file      *os.File
	encoding  string
	rate      int
	channels  int
	bits      int
	frames    uint64
	flacMD5   [16]byte
	hasMD5    bool
	wav       *wavSource
	flac      *flacSource
	ints      []int32
	floats    []float64
	blockSize int
}

type pcmBlock struct {
	ints     []int32
	floats   []float64
	frames   int
	isFloat  bool
	progress float64
}

type accumulator struct {
	report   *Report
	pcmHash  hash.Hash
	metrics  *metrics
	usedBits uint32
	bitsSeen bool
	clipped  uint64
	frames   uint64
	lastRail []uint32
	railRun  []int
}

func AnalyzeFile(ctx context.Context, path string, progress ProgressFunc) (Report, error) {
	return New().Analyze(ctx, path, progress)
}

func (analyzer) Analyze(ctx context.Context, path string, progress ProgressFunc) (Report, error) {
	started := time.Now()
	report := Report{Path: path, Status: Inconclusive, AnalyzerVersion: version, ProvenanceCertainty: Unknown, Findings: []Finding{}}
	file, err := os.Open(path)
	if err != nil {
		return report, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return report, err
	}
	if !info.Mode().IsRegular() {
		file.Close()
		return report, fmt.Errorf("fidelity: not a regular file: %s", path)
	}
	report.Size, report.ModUnixNano = info.Size(), info.ModTime().UnixNano()
	fileHash, err := hashReaderProgress(ctx, file, func(done int64) {
		if progress != nil {
			progress(Progress{BytesDone: done, BytesTotal: report.Size, Fraction: 0.5 * float64(done) / float64(max(1, report.Size))})
		}
	})
	if err != nil {
		file.Close()
		return report, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		file.Close()
		return report, err
	}
	report.SHA256 = fileHash
	src, err := openSource(file, path)
	if err != nil {
		file.Close()
		report.Findings = append(report.Findings, Finding{"unsupported_or_invalid_source", "ERROR", err.Error()})
		report.Integrity = "NOT_DECODED"
		if errors.Is(err, ErrUnsupportedSource) {
			report.Findings[0].Severity = "INFO"
			report.Status = Inconclusive
		} else {
			report.Status = Corrupted
		}
		return report, nil
	}
	defer src.Close()
	report.Encoding, report.EncodingCertainty = src.encoding, Verified
	report.SampleRate, report.Channels, report.NominalBits = src.rate, src.channels, src.bits
	report.NominalCertainty = Verified
	report.FLACMD5, report.FLACMD5Status = src.md5Evidence()
	a := &accumulator{report: &report, pcmHash: sha256.New(), metrics: newMetrics(src.rate, src.channels)}
	integerPCM := stringsHasPCM(src.encoding)
	if integerPCM {
		report.PCMHashAlgorithm = "sha256:musme-pcm-s32le-v1:header+interleaved-original-channels"
	} else {
		report.PCMHashAlgorithm = "sha256:musme-float64le-v1:header+interleaved-original-channels"
	}
	header := fmt.Sprintf("musme-pcm-v1\nrate=%d\nchannels=%d\nsample=%s\n", src.rate, src.channels, map[bool]string{true: "s32le-interleaved-left-aligned", false: "float64le-interleaved-ieee754"}[integerPCM])
	_, _ = io.WriteString(a.pcmHash, header)
	for {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		block, err := src.read()
		if err != nil {
			if err == io.EOF {
				report.Integrity = "DECODED_TO_END"
				break
			}
			report.Integrity = "DECODE_ERROR"
			report.Findings = append(report.Findings, Finding{"decode_failed", "ERROR", err.Error()})
			if errors.Is(err, ErrUnsupportedSource) {
				report.Integrity = "NOT_DECODED"
				report.Status = Inconclusive
				report.Findings[len(report.Findings)-1].Severity = "INFO"
			} else {
				report.Status = Corrupted
			}
			break
		}
		if block.frames == 0 {
			report.Integrity = "DECODED_TO_END"
			break
		}
		a.consume(block)
		if progress != nil {
			progress(Progress{BytesDone: int64(float64(report.Size) * (0.5 + 0.5*block.progress)), BytesTotal: report.Size, FramesDone: a.frames, Fraction: 0.5 + 0.5*block.progress})
		}
	}
	report.Frames = a.frames
	report.DurationSeconds = float64(a.frames) / float64(src.rate)
	report.ClippedSamples = a.clipped
	report.PCMHash = hex.EncodeToString(a.pcmHash.Sum(nil))
	if report.Integrity == "DECODED_TO_END" {
		if src.frames != 0 && src.frames != a.frames {
			report.Integrity = "FRAME_COUNT_MISMATCH"
			report.Status = Corrupted
			report.Findings = append(report.Findings, Finding{"frame_count_mismatch", "ERROR", fmt.Sprintf("header=%d decoded=%d", src.frames, a.frames)})
		}
		if src.hasMD5 && src.bits <= 24 {
			report.FLACMD5Status = "MATCH"
			digest := src.flac.md5.Sum(nil)
			if string(digest) != string(src.flacMD5[:]) {
				report.FLACMD5Status = "MISMATCH"
				report.Integrity = "FLAC_MD5_MISMATCH"
				report.Status = Corrupted
				report.Findings = append(report.Findings, Finding{"flac_audio_md5_mismatch", "ERROR", "decoded audio does not match STREAMINFO MD5"})
			}
		}
	}
	if a.bitsSeen && src.bits > 0 && integerPCM {
		effective := effectiveBits(a.usedBits, src.bits)
		report.EffectiveBits = &effective
		filled := effective < src.bits
		report.BitFilled = &filled
		if filled && src.bits >= 20 {
			report.Findings = append(report.Findings, Finding{"bit_fill_detected", "WARNING", fmt.Sprintf("container=%d bits; nonzero sample bits reach only %d", src.bits, effective)})
		}
	}
	report.SamplePeakDBFS = a.metrics.peak.report()
	a.metrics.finishTruePeak()
	report.TruePeakDBFS = a.metrics.truePeak.report()
	report.TruePeakMethod = truePeakMethod
	report.IntegratedLUFS, report.LoudnessRangeLU, report.DynamicRangeDB = a.metrics.loudness()
	report.SpectralCutoffHz = a.metrics.spectrum.report(src.rate)
	report.UpsamplingSuspected, report.LossyTranscodeSuspected = a.metrics.spectrum.provenance(src.rate)
	if report.UpsamplingSuspected != nil && *report.UpsamplingSuspected {
		report.Findings = append(report.Findings, Finding{"possible_upsampling", "WARNING", "high-rate source has negligible energy above one-quarter of its Nyquist frequency; upsampling or intentional low-pass filtering is possible, provenance is unknown"})
	}
	if report.LossyTranscodeSuspected != nil && *report.LossyTranscodeSuspected {
		report.Findings = append(report.Findings, Finding{"possible_lossy_transcode", "WARNING", "sharp high-frequency cutoff is consistent with lossy transcoding or intentional low-pass filtering, provenance is unknown"})
	}
	report.Findings = append(report.Findings, a.metrics.findings()...)
	finalizeStatus(&report)
	report.ElapsedMS = time.Since(started).Milliseconds()
	return report, nil
}

func hashFile(ctx context.Context, path string) (string, error) {
	return hashFileProgress(ctx, path, nil)
}

func hashFileProgress(ctx context.Context, path string, progress func(int64)) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	return hashReaderProgress(ctx, file, progress)
}

func hashReader(ctx context.Context, reader io.Reader) (string, error) {
	return hashReaderProgress(ctx, reader, nil)
}

func hashReaderProgress(ctx context.Context, reader io.Reader, progress func(int64)) (string, error) {
	h := sha256.New()
	buf := make([]byte, 128*1024)
	var done int64
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, err := reader.Read(buf)
		done += int64(n)
		_, _ = h.Write(buf[:n])
		if progress != nil {
			progress(done)
		}
		if err == io.EOF {
			return hex.EncodeToString(h.Sum(nil)), nil
		}
		if err != nil {
			return "", err
		}
	}
}

func stringsHasPCM(encoding string) bool {
	return encoding == "flac" || len(encoding) >= 3 && encoding[:3] == "pcm"
}

func (a *accumulator) consume(block pcmBlock) {
	frames := block.frames
	values := make([]float64, frames*a.report.Channels)
	positiveRail := uint32((1<<(a.report.NominalBits-1))-1) << uint(32-a.report.NominalBits)
	for i := range values {
		if block.isFloat {
			values[i] = block.floats[i] * float64(int64(1)<<31)
			var raw [8]byte
			binary.LittleEndian.PutUint64(raw[:], math.Float64bits(block.floats[i]))
			_, _ = a.pcmHash.Write(raw[:])
			if math.Abs(block.floats[i]) >= 1 {
				a.clipped++
			}
		} else {
			v := block.ints[i]
			values[i] = float64(v)
			var raw [4]byte
			binary.LittleEndian.PutUint32(raw[:], uint32(v))
			_, _ = a.pcmHash.Write(raw[:])
			sampleBits := uint32(block.ints[i])
			if sampleBits == 1<<31 || sampleBits == positiveRail {
				a.countRail(i%a.report.Channels, sampleBits)
			} else {
				a.endRail(i % a.report.Channels)
			}
			a.usedBits |= sampleBits & 0x7fffffff
		}
	}
	a.bitsSeen = true
	a.frames += uint64(frames)
	a.metrics.add(values, frames)
}

func (a *accumulator) countRail(channel int, value uint32) {
	if len(a.lastRail) != a.report.Channels {
		a.lastRail, a.railRun = make([]uint32, a.report.Channels), make([]int, a.report.Channels)
	}
	if a.railRun[channel] > 0 && a.lastRail[channel] == value {
		a.clipped++
	} else {
		a.railRun[channel] = 0
	}
	a.lastRail[channel], a.railRun[channel] = value, a.railRun[channel]+1
}

func (a *accumulator) endRail(channel int) {
	if channel < len(a.railRun) {
		a.railRun[channel] = 0
	}
}

func (s *source) md5Evidence() (string, string) {
	if !s.hasMD5 {
		return "", "NOT_PRESENT"
	}
	allZero := true
	for _, b := range s.flacMD5 {
		allZero = allZero && b == 0
	}
	if allZero {
		return "00000000000000000000000000000000", "UNSET"
	}
	return fmt.Sprintf("%x", s.flacMD5), "PENDING"
}

func effectiveBits(bits uint32, nominal int) int {
	if bits == 0 {
		return 0
	}
	trailing := 0
	for bits&1 == 0 {
		bits >>= 1
		trailing++
	}
	return max(0, nominal-max(0, trailing-(32-nominal)))
}

func finalizeStatus(r *Report) {
	if r.Status == Corrupted {
		return
	}
	if r.ClippedSamples > 0 {
		r.Findings = append(r.Findings, Finding{"sample_clipping", "WARNING", fmt.Sprintf("%d repeated full-scale samples detected", r.ClippedSamples)})
	}
	if r.TruePeakDBFS != nil && *r.TruePeakDBFS >= 0 {
		r.Findings = append(r.Findings, Finding{"true_peak_over_0_dbfs", "WARNING", "interpolated peak exceeds 0 dBFS"})
	}
	for _, f := range r.Findings {
		if f.Severity == "ERROR" {
			r.Status = Corrupted
			return
		}
		if f.Severity == "WARNING" {
			r.Status = Suspect
		}
	}
	if r.Status == Inconclusive && r.Integrity == "DECODED_TO_END" {
		r.Status = Clean
	}
}

type cached struct {
	inner AudioAnalyzer
	mu    sync.Mutex
	cache map[string]Report
}

func WithMemoryCache(inner AudioAnalyzer) AudioAnalyzer {
	return &cached{inner: inner, cache: make(map[string]Report)}
}

func (c *cached) Analyze(ctx context.Context, path string, progress ProgressFunc) (Report, error) {
	fileHash, err := hashFileProgress(ctx, path, func(done int64) {
		if progress != nil {
			progress(Progress{BytesDone: done})
		}
	})
	if err != nil {
		return Report{}, err
	}
	key := fmt.Sprintf("%s\n%s\n%s", filepath.Clean(path), fileHash, version)
	c.mu.Lock()
	if cachedReport, ok := c.cache[key]; ok && validCachedReport(cachedReport, path, fileHash) {
		c.mu.Unlock()
		return cachedReport, nil
	}
	c.mu.Unlock()
	report, err := c.inner.Analyze(ctx, path, progress)
	if err == nil && report.SHA256 == fileHash && (report.Status == Clean || report.Status == Suspect) {
		c.mu.Lock()
		c.cache[key] = report
		c.mu.Unlock()
	}
	return report, err
}

func MarshalReport(report Report) ([]byte, error) { return json.MarshalIndent(report, "", "  ") }

var ErrCancelled = errors.New("fidelity: cancelled")
