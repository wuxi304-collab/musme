package fidelity

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/mewkiz/flac"
	"github.com/mewkiz/flac/frame"
	"github.com/mewkiz/flac/meta"
)

func writeTestWAV(t *testing.T, bits, frames int, sample func(i int) int32) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.wav")
	width := bits / 8
	data := make([]byte, frames*2*width)
	for i := 0; i < frames; i++ {
		for channel := 0; channel < 2; channel++ {
			value := sample(i)
			offset := (i*2 + channel) * width
			switch width {
			case 2:
				binary.LittleEndian.PutUint16(data[offset:], uint16(int16(value)))
			case 3:
				put24(data[offset:], int32(value))
			}
		}
	}
	var body bytes.Buffer
	body.WriteString("WAVEfmt ")
	binary.Write(&body, binary.LittleEndian, uint32(16))
	binary.Write(&body, binary.LittleEndian, uint16(1))
	binary.Write(&body, binary.LittleEndian, uint16(2))
	binary.Write(&body, binary.LittleEndian, uint32(48000))
	binary.Write(&body, binary.LittleEndian, uint32(48000*2*width))
	binary.Write(&body, binary.LittleEndian, uint16(2*width))
	binary.Write(&body, binary.LittleEndian, uint16(bits))
	body.WriteString("data")
	binary.Write(&body, binary.LittleEndian, uint32(len(data)))
	body.Write(data)
	file := make([]byte, 4)
	binary.LittleEndian.PutUint32(file, uint32(body.Len()))
	file = append([]byte("RIFF"), file...)
	file = append(file, body.Bytes()...)
	if err := os.WriteFile(path, file, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func put24(dst []byte, value int32) {
	u := uint32(value)
	dst[0], dst[1], dst[2] = byte(u), byte(u>>8), byte(u>>16)
}

func writeTestExtensibleWAV(t *testing.T, validBits, frames int, sample func(i int) int32) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.wav")
	data := make([]byte, frames*2*4)
	for i := 0; i < frames; i++ {
		for channel := 0; channel < 2; channel++ {
			binary.LittleEndian.PutUint32(data[(i*2+channel)*4:], uint32(sample(i)))
		}
	}
	var body bytes.Buffer
	body.WriteString("WAVEfmt ")
	binary.Write(&body, binary.LittleEndian, uint32(40))
	binary.Write(&body, binary.LittleEndian, uint16(0xfffe))
	binary.Write(&body, binary.LittleEndian, uint16(2))
	binary.Write(&body, binary.LittleEndian, uint32(48000))
	binary.Write(&body, binary.LittleEndian, uint32(48000*2*4))
	binary.Write(&body, binary.LittleEndian, uint16(2*4))
	binary.Write(&body, binary.LittleEndian, uint16(32))
	binary.Write(&body, binary.LittleEndian, uint16(22))
	binary.Write(&body, binary.LittleEndian, uint16(validBits))
	binary.Write(&body, binary.LittleEndian, uint32(3))
	body.Write([]byte{1, 0, 0, 0, 0, 0, 0x10, 0, 0x80, 0, 0, 0xaa, 0, 0x38, 0x9b, 0x71})
	body.WriteString("data")
	binary.Write(&body, binary.LittleEndian, uint32(len(data)))
	body.Write(data)
	file := make([]byte, 4)
	binary.LittleEndian.PutUint32(file, uint32(body.Len()))
	file = append([]byte("RIFF"), file...)
	file = append(file, body.Bytes()...)
	if err := os.WriteFile(path, file, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func writeTestRF64WAV(t *testing.T, frames int, sample func(i int) int32) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.wav")
	data := make([]byte, frames*2*2)
	for i := 0; i < frames; i++ {
		for channel := 0; channel < 2; channel++ {
			binary.LittleEndian.PutUint16(data[(i*2+channel)*2:], uint16(int16(sample(i))))
		}
	}
	var body bytes.Buffer
	body.WriteString("WAVEds64")
	binary.Write(&body, binary.LittleEndian, uint32(28))
	body.Write(make([]byte, 8))
	binary.Write(&body, binary.LittleEndian, uint64(len(data)))
	binary.Write(&body, binary.LittleEndian, uint64(frames))
	binary.Write(&body, binary.LittleEndian, uint32(0))
	body.WriteString("fmt ")
	binary.Write(&body, binary.LittleEndian, uint32(16))
	binary.Write(&body, binary.LittleEndian, uint16(1))
	binary.Write(&body, binary.LittleEndian, uint16(2))
	binary.Write(&body, binary.LittleEndian, uint32(48000))
	binary.Write(&body, binary.LittleEndian, uint32(48000*2*2))
	binary.Write(&body, binary.LittleEndian, uint16(2*2))
	binary.Write(&body, binary.LittleEndian, uint16(16))
	body.WriteString("data")
	binary.Write(&body, binary.LittleEndian, uint32(0xffffffff))
	body.Write(data)
	file := make([]byte, 4)
	binary.LittleEndian.PutUint32(file, uint32(body.Len()))
	binary.LittleEndian.PutUint64(body.Bytes()[12:20], uint64(body.Len()))
	file = append([]byte("RF64"), file...)
	file = append(file, body.Bytes()...)
	if err := os.WriteFile(path, file, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// Valid bits in an extensible container must not be confused with container width.
func TestExtensibleWAVUsesValidBitDepth(t *testing.T) {
	tests := []struct {
		name      string
		sample    func(i int) int32
		effective int
		bitFilled bool
	}{
		{"24 valid bits", func(i int) int32 {
			if i%2 == 0 {
				return 0x12345600
			}
			return 0x12345700
		}, 24, false},
		{"16 significant bits", func(i int) int32 {
			if i%2 == 0 {
				return 0x12340000
			}
			return 0x12350000
		}, 16, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeTestExtensibleWAV(t, 24, 12000, test.sample)
			report, err := AnalyzeFile(context.Background(), path, nil)
			if err != nil {
				t.Fatal(err)
			}
			if report.Encoding != "pcm-24" || report.NominalBits != 24 || report.EffectiveBits == nil || *report.EffectiveBits != test.effective || report.BitFilled == nil || *report.BitFilled != test.bitFilled {
				t.Fatalf("unexpected extensible WAV report: %+v", report)
			}
		})
	}
}

// RF64 data uses a sentinel length that must be replaced before bounds checking.
func TestAcceptsValidRF64WAV(t *testing.T) {
	path := writeTestRF64WAV(t, 1000, func(i int) int32 { return int32(i) })
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != Clean || report.Integrity != "DECODED_TO_END" || report.Frames != 1000 {
		t.Fatalf("valid RF64 rejected: %+v", report)
	}
}

// Unsigned 8-bit PCM is bipolar with digital silence at 128.
func TestUnsigned8BitPCMUsesBipolarZero(t *testing.T) {
	for raw, want := range map[byte]int32{0: -128 << 24, 128: 0, 255: 127 << 24} {
		if got := integerSample([]byte{raw}, 8, true); got != want {
			t.Fatalf("8-bit sample %d decoded as %d, want %d", raw, got, want)
		}
	}
}

func writeTestFLAC(t *testing.T, bits, frames int, sample func(i int) int32) string {
	t.Helper()
	return writeTestFLACBlocks(t, bits, frames, sample)
}

func writeTestFLACBlocks(t *testing.T, bits, frames int, sample func(i int) int32, blocks ...*meta.Block) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.flac")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info := &meta.StreamInfo{BlockSizeMin: 4096, BlockSizeMax: 4096, SampleRate: 48000, NChannels: 2, BitsPerSample: uint8(bits), NSamples: uint64(frames)}
	encoder, err := flac.NewEncoder(file, info, blocks...)
	if err != nil {
		t.Fatal(err)
	}
	encoder.AnalysisEnabled = false
	for start := 0; start < frames; start += 4096 {
		count := min(4096, frames-start)
		f := &frame.Frame{Header: frame.Header{BlockSize: uint16(count), SampleRate: 48000, Channels: frame.ChannelsLR, BitsPerSample: uint8(bits), Num: uint64(start)}, Subframes: []*frame.Subframe{{SubHeader: frame.SubHeader{Pred: frame.PredVerbatim}, NSamples: count, Samples: make([]int32, count)}, {SubHeader: frame.SubHeader{Pred: frame.PredVerbatim}, NSamples: count, Samples: make([]int32, count)}}}
		for i := 0; i < count; i++ {
			f.Subframes[0].Samples[i] = sample(start + i)
			f.Subframes[1].Samples[i] = sample(start + i)
		}
		if err := encoder.WriteFrame(f); err != nil {
			t.Fatal(err)
		}
	}
	if err := encoder.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// The same integer audio in WAV and FLAC must have the same canonical PCM hash.
func TestCanonicalPCMHashAcrossContainers(t *testing.T) {
	sample := func(i int) int32 { return int32(i%20000) - 10000 }
	wav := writeTestWAV(t, 16, 9000, sample)
	flacPath := writeTestFLAC(t, 16, 9000, sample)
	wavReport, err := AnalyzeFile(context.Background(), wav, nil)
	if err != nil {
		t.Fatal(err)
	}
	flacReport, err := AnalyzeFile(context.Background(), flacPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if wavReport.Status != Clean || flacReport.Status != Clean {
		t.Fatalf("clean files classified %s / %s: %+v", wavReport.Status, flacReport.Status, append(wavReport.Findings, flacReport.Findings...))
	}
	if wavReport.PCMHash == "" || wavReport.PCMHash != flacReport.PCMHash {
		t.Fatalf("PCM hashes differ: %s / %s", wavReport.PCMHash, flacReport.PCMHash)
	}
	if flacReport.FLACMD5Status != "MATCH" {
		t.Fatalf("FLAC MD5: %s", flacReport.FLACMD5Status)
	}
}

// A zero frame bit depth means use STREAMINFO, so MD5 must still hash the samples.
func TestFLACHashUsesStreamInfoBitDepth(t *testing.T) {
	f := &frame.Frame{Header: frame.Header{BitsPerSample: 0}, Subframes: []*frame.Subframe{{Samples: []int32{1, -2}}, {Samples: []int32{3, -4}}}}
	digest := md5.New()
	hashFLACFrame(f, digest, 16)
	want := md5.Sum([]byte{1, 0, 3, 0, 0xfe, 0xff, 0xfc, 0xff})
	if digest.Sum(nil) == nil || string(digest.Sum(nil)) != string(want[:]) || f.BitsPerSample != 16 {
		t.Fatalf("frame hash=%x bits=%d, want %x and 16 bits", digest.Sum(nil), f.BitsPerSample, want)
	}
}

// A 24-bit container carrying exact 16-bit values must report bit filling.
func TestDetectsBitFillWithoutUpsamplingConfound(t *testing.T) {
	sample := func(i int) int32 { return (int32(i%65536) - 32768) * 256 }
	path := writeTestWAV(t, 24, 12000, sample)
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.SampleRate != 48000 || report.EffectiveBits == nil || *report.EffectiveBits != 16 || report.BitFilled == nil || !*report.BitFilled || report.Status != Suspect {
		t.Fatalf("unexpected bit-fill report: %+v", report)
	}
}

// Full-scale consecutive samples must be counted rather than hidden by peak-only reporting.
func TestCountsClippedSamples(t *testing.T) {
	path := writeTestWAV(t, 16, 5000, func(i int) int32 {
		if i < 100 {
			return 32767
		}
		if i < 200 {
			return -32768
		}
		return 0
	})
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.ClippedSamples != 396 || report.Status != Suspect {
		t.Fatalf("clipped samples=%d status=%s", report.ClippedSamples, report.Status)
	}
}

// Cancellation must stop analysis instead of continuing a long decode.
func TestCancellationStopsAnalysis(t *testing.T) {
	path := writeTestWAV(t, 16, 480000, func(i int) int32 { return int32(i % 30000) })
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	_, err := AnalyzeFile(ctx, path, func(Progress) { calls++; cancel() })
	if err != context.Canceled || calls == 0 {
		t.Fatalf("err=%v progress calls=%d", err, calls)
	}
}

// Truncated sample data must be corruption, not a clean shorter recording.
func TestRejectsTruncatedWAVData(t *testing.T) {
	path := writeTestWAV(t, 16, 1000, func(i int) int32 { return int32(i) })
	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(4042); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != Corrupted || report.Integrity != "NOT_DECODED" {
		t.Fatalf("truncated WAV report: %+v", report)
	}
}

// A valid but unsupported codec is unknown, not evidence of corruption.
func TestUnsupportedSourceIsInconclusive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "track.mp3")
	if err := os.WriteFile(path, []byte("ID3\x04\x00\x00\x00\x00\x00\x00"), 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != Inconclusive || report.Integrity != "NOT_DECODED" {
		t.Fatalf("unsupported source report: %+v", report)
	}
}

// A recognized WAV container with an unsupported codec is inconclusive, not corrupt.
func TestUnsupportedWAVEncodingIsInconclusive(t *testing.T) {
	path := writeTestWAV(t, 16, 1000, func(i int) int32 { return int32(i) })
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	binary.LittleEndian.PutUint16(data[20:22], 6)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != Inconclusive || report.Integrity != "NOT_DECODED" {
		t.Fatalf("unsupported WAV report: %+v", report)
	}
}

// Compressed WAV formats are unsupported even when their PCM-specific fields are not meaningful.
func TestUnsupportedCompressedWAVIsInconclusive(t *testing.T) {
	path := writeTestWAV(t, 16, 1000, func(i int) int32 { return int32(i) })
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	binary.LittleEndian.PutUint16(data[20:22], 0x31)
	binary.LittleEndian.PutUint16(data[32:34], 65)
	binary.LittleEndian.PutUint16(data[34:36], 0)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != Inconclusive || report.Integrity != "NOT_DECODED" {
		t.Fatalf("compressed WAV report: %+v", report)
	}
}

// Reserved low bits in an extensible WAV must be zero rather than changing the PCM identity.
func TestRejectsNonzeroExtensibleWAVPadding(t *testing.T) {
	path := writeTestExtensibleWAV(t, 16, 1000, func(i int) int32 { return 0x12340001 })
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != Corrupted || report.Integrity != "DECODE_ERROR" {
		t.Fatalf("nonzero valid-bit padding accepted: %+v", report)
	}
}

// The RIFF extent must cover every byte it declares, even after the audio data chunk.
func TestRejectsDeclaredRIFFExtentPastEOF(t *testing.T) {
	path := writeTestWAV(t, 16, 1000, func(i int) int32 { return int32(i) })
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	binary.LittleEndian.PutUint32(data[4:8], uint32(len(data)-8+100))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != Corrupted || report.Integrity != "NOT_DECODED" {
		t.Fatalf("truncated RIFF extent accepted: %+v", report)
	}
}

// Chunks after data still belong to the RIFF container and must have valid lengths.
func TestRejectsMalformedTrailingWAVChunk(t *testing.T) {
	path := writeTestWAV(t, 16, 1000, func(i int) int32 { return int32(i) })
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte{'J', 'U', 'N', 'K', 4, 0, 0, 0}); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	binary.LittleEndian.PutUint32(data[4:8], uint32(len(data)-8))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != Corrupted || report.Integrity != "NOT_DECODED" {
		t.Fatalf("malformed trailing chunk accepted: %+v", report)
	}
}

// STREAMINFO limits and sample format must agree with every encoded frame.
func TestRejectsFLACStreamInfoFrameMismatch(t *testing.T) {
	tests := []struct {
		name   string
		mutate func([]byte)
	}{
		{"maximum block size", func(data []byte) { binary.LittleEndian.PutUint16(data[10:12], 1) }},
		{"sample rate", func(data []byte) {
			value := binary.BigEndian.Uint64(data[18:26]) & 0xfffff
			binary.BigEndian.PutUint64(data[18:26], value<<44)
		}},
		{"bit depth", func(data []byte) {
			bits := ((uint16(data[26]&1) << 4) | uint16(data[27]>>4)) + 1
			bits = 24
			data[26] = data[26]&0xfe | byte(bits>>4)
			data[27] = data[27]&0x0f | byte(bits&0xf)<<4
		}},
		{"channels", func(data []byte) { data[26] = data[26]&0xf1 | 0x08 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeTestFLAC(t, 16, 9000, func(i int) int32 { return int32(i % 10000) })
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			test.mutate(data)
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}
			report, err := AnalyzeFile(context.Background(), path, nil)
			if err != nil {
				t.Fatal(err)
			}
			if report.Status != Corrupted || report.Integrity == "DECODED_TO_END" {
				t.Fatalf("mismatched STREAMINFO accepted: status=%s integrity=%s findings=%+v", report.Status, report.Integrity, report.Findings)
			}
		})
	}
}

// Legal UTF-8 comment values must not turn an intact FLAC into CORRUPTED.
func TestAcceptsUTF8FLACVorbisComments(t *testing.T) {
	vendor := "测试编码器"
	tags := [][2]string{{"TITLE", "无损音频"}, {"ARTIST", "演奏者"}}
	length := 4 + len(vendor) + 4
	for _, tag := range tags {
		length += 4 + len(tag[0]) + 1 + len(tag[1])
	}
	comment := &meta.Block{Type: meta.TypeVorbisComment, Length: int64(length), Body: &meta.VorbisComment{Vendor: vendor, Tags: tags}}
	path := writeTestFLACBlocks(t, 16, 1000, func(i int) int32 { return int32(i) }, comment)
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != Clean || report.Integrity != "DECODED_TO_END" {
		t.Fatalf("legal UTF-8 comments rejected: status=%s integrity=%s findings=%+v", report.Status, report.Integrity, report.Findings)
	}
}

// A Vorbis comment must not claim tags beyond its declared metadata block.
func TestRejectsFLACVorbisCommentOverread(t *testing.T) {
	comment := &meta.Block{Type: meta.TypeVorbisComment, Length: 31, Body: &meta.VorbisComment{Vendor: "musme-test", Tags: [][2]string{{"TEST", "value"}}}}
	path := writeTestFLACBlocks(t, 16, 1000, func(i int) int32 { return int32(i) }, comment)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	index := bytes.Index(data, []byte("TEST=value"))
	if index < 4 {
		t.Fatal("encoded test tag not found")
	}
	binary.LittleEndian.PutUint32(data[index-8:index-4], 10)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != Corrupted || report.Integrity != "NOT_DECODED" {
		t.Fatalf("invalid comment accepted: %+v", report)
	}
}

// True-peak interpolation state must survive decoder block boundaries.
func TestTruePeakStateSurvivesBlockBoundaries(t *testing.T) {
	values := make([]float64, 48000*2)
	for i := 0; i < 48000; i++ {
		value := float64(math.MaxInt32) * math.Sin(2*math.Pi*float64(i%48)/48)
		values[i*2], values[i*2+1] = value, value
	}
	whole, split := newMetrics(48000, 2), newMetrics(48000, 2)
	whole.add(values, len(values)/2)
	split.add(values[:4096*2], 4096)
	split.add(values[4096*2:], (len(values)-4096*2)/2)
	whole.finishTruePeak()
	split.finishTruePeak()
	if *whole.truePeak.report() != *split.truePeak.report() {
		t.Fatalf("blocking changed true peak: whole=%f split=%f", *whole.truePeak.report(), *split.truePeak.report())
	}
}

// The FFT must place a bin-centred tone in that bin rather than spreading its energy.
func TestFFTLocatesBinCentredTone(t *testing.T) {
	const size = 4096
	real, imag := make([]float64, size), make([]float64, size)
	for i := range real {
		real[i] = math.Sin(2 * math.Pi * 1536 * float64(i) / float64(size))
	}
	fft(real, imag, false)
	peak := 0
	for bin := 1; bin < len(real)/2; bin++ {
		if real[bin]*real[bin]+imag[bin]*imag[bin] > real[peak]*real[peak]+imag[peak]*imag[peak] {
			peak = bin
		}
	}
	if peak != 1536 {
		t.Fatalf("tone peak bin=%d, want 1536", peak)
	}
}

// A sharp synthetic cutoff must raise a review warning, not a provenance claim.
func TestDetectsSharpSpectralCutoff(t *testing.T) {
	path := writeTestWAV(t, 16, 48000, func(i int) int32 {
		time := float64(i) / 48000
		return int32(math.Round(12000 * (math.Sin(2*math.Pi*5000*time) + math.Sin(2*math.Pi*19200*time))))
	})
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.LossyTranscodeSuspected == nil || !*report.LossyTranscodeSuspected || report.ProvenanceCertainty != Unknown {
		t.Fatalf("sharp cutoff not reported as unknown provenance: suspect=%v certainty=%s findings=%+v", report.LossyTranscodeSuspected, report.ProvenanceCertainty, report.Findings)
	}
}

// Spectral heuristics must flag hard bandwidth loss without flagging full-band or silent input.
func TestSpectralProvenanceHeuristics(t *testing.T) {
	spectrum := func(rate int, bands map[int]float64) *spectral {
		s := &spectral{size: 4096, power: make([]float64, 2049), frames: 1}
		starts := make([]int, 0, len(bands))
		for start := range bands {
			starts = append(starts, start)
		}
		sort.Ints(starts)
		for bin := 1; bin < len(s.power); bin++ {
			frequency := float64(bin) / float64(s.size)
			for index, low := range starts {
				high := rate / 2
				if index+1 < len(starts) {
					high = starts[index+1]
				}
				if float64(low)/float64(rate) <= frequency && frequency < float64(high)/float64(rate) {
					s.power[bin] = bands[low]
				}
			}
		}
		return s
	}
	fullBand := spectrum(96000, map[int]float64{0: 1})
	if value, _ := fullBand.provenance(96000); value == nil || *value {
		t.Fatalf("full-band 96 kHz source flagged as upsampled: %v", value)
	}
	upsampled := spectrum(96000, map[int]float64{1920: 1, 24000: 1e-12})
	if value, _ := upsampled.provenance(96000); value == nil || !*value {
		t.Fatalf("low-bandwidth 96 kHz source not flagged: %v", value)
	}
	lossy := spectrum(44100, map[int]float64{15876: 1, 19404: 1e-10})
	if _, value := lossy.provenance(44100); value == nil || !*value {
		t.Fatalf("hard-cutoff 44.1 kHz source not flagged: %v", value)
	}
	gradual := spectrum(44100, map[int]float64{8820: 1, 17640: 0.01, 19404: 0.001})
	if _, value := gradual.provenance(44100); value == nil || *value {
		t.Fatalf("gradual low-pass source flagged as lossy: %v", value)
	}
	silent := spectrum(96000, nil)
	if value, _ := silent.provenance(96000); value != nil {
		t.Fatalf("silent source given a spectral verdict: %v", value)
	}
}

// Cache identity must follow bytes even when size and mtime are preserved.
func TestMemoryCacheRejectsSameMetadataReplacement(t *testing.T) {
	path := writeTestWAV(t, 16, 1000, func(i int) int32 { return int32(i) })
	calls := 0
	inner := AudioAnalyzerFunc(func(ctx context.Context, path string, progress ProgressFunc) (Report, error) {
		calls++
		return AnalyzeFile(ctx, path, progress)
	})
	analyzer := WithMemoryCache(inner)
	first, err := analyzer.Analyze(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := analyzer.Analyze(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || first.PCMHash != second.PCMHash {
		t.Fatalf("cache hit failed: calls=%d", calls)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, mustTestWAV(t, 16, 1000, func(i int) int32 { return int32(-i) }), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	third, err := analyzer.Analyze(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || third.PCMHash == first.PCMHash {
		t.Fatalf("stale cache hit: calls=%d", calls)
	}
}

type AudioAnalyzerFunc func(context.Context, string, ProgressFunc) (Report, error)

func (f AudioAnalyzerFunc) Analyze(ctx context.Context, path string, progress ProgressFunc) (Report, error) {
	return f(ctx, path, progress)
}

func mustTestWAV(t *testing.T, bits, frames int, sample func(int) int32) []byte {
	t.Helper()
	path := writeTestWAV(t, bits, frames, sample)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// EBU R128 short-term windows advance every 100 ms rather than once per second.
func TestLoudnessRangeUsesOverlappingWindows(t *testing.T) {
	m := newMetrics(48000, 2)
	m.blockEnergies = make([]float64, 40)
	for i := range m.blockEnergies {
		m.blockEnergies[i] = 1
	}
	_, _, _ = m.loudness()
	if len(m.shortEnergies) != 11 {
		t.Fatalf("short-term windows=%d, want 11", len(m.shortEnergies))
	}
}

// Loudness of a full-scale sine is defined by BS.1770 and must agree within 0.2 LU.
func TestLoudnessMatchesFullScaleSineReference(t *testing.T) {
	const frequency = 1000
	path := writeTestWAV(t, 16, 48000*4, func(i int) int32 {
		return int32(math.Round(math.MaxInt16 * math.Sin(2*math.Pi*float64(frequency)*float64(i)/48000)))
	})
	report, err := AnalyzeFile(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.IntegratedLUFS == nil || math.Abs(*report.IntegratedLUFS) > 0.2 {
		t.Fatalf("integrated LUFS=%v, want 0.0", report.IntegratedLUFS)
	}
	if report.ClippedSamples != 0 {
		t.Fatalf("isolated full-scale peaks counted as clipping: %d", report.ClippedSamples)
	}
	if report.TruePeakDBFS == nil {
		t.Fatal("true peak is missing")
	}
	if math.Abs(*report.TruePeakDBFS) > 0.001 {
		t.Fatalf("true peak=%f, want 0 dBFS for an exactly reconstructed full-scale sine", *report.TruePeakDBFS)
	}
}
