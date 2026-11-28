package fidelity

import (
	"bufio"
	"bytes"
	"crypto/md5"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"io"
	"math"
	"os"
	"unicode/utf8"

	"github.com/mewkiz/flac"
	"github.com/mewkiz/flac/frame"
)

const blockFrames = 4096

var ErrUnsupportedSource = errors.New("fidelity: unsupported audio source")

func openSource(file *os.File, path string) (*source, error) {
	var src *source
	head := make([]byte, 12)
	n, err := io.ReadFull(file, head)
	if err != nil {
		if n >= 3 && string(head[:3]) == "ID3" {
			return nil, ErrUnsupportedSource
		}
		return nil, err
	}
	if n == 12 && string(head[:4]) == "fLaC" {
		src, err = openFLAC(file)
	} else if n == 12 && (string(head[:4]) == "RIFF" || string(head[:4]) == "RF64") && string(head[8:]) == "WAVE" {
		src, err = openWAV(file, string(head[:4]) == "RF64")
	} else {
		err = ErrUnsupportedSource
	}
	if err != nil {
		return nil, err
	}
	src.path, src.file, src.blockSize = path, file, blockFrames
	return src, nil
}

func (s *source) Close() {
	if s.flac != nil {
		_ = s.flac.stream.Close()
	}
	_ = s.file.Close()
}

func (s *source) read() (pcmBlock, error) {
	s.ints = s.ints[:0]
	s.floats = s.floats[:0]
	var block pcmBlock
	var err error
	if s.flac != nil {
		block, err = s.flac.read(s)
	} else {
		block, err = s.wav.read(s)
	}
	block.isFloat = s.wav != nil && s.wav.float
	return block, err
}

type wavSource struct {
	data      *io.SectionReader
	align     int
	width     int
	bits      int
	float     bool
	unsigned  bool
	validBits int
	remaining uint64
	total     uint64
	readBytes uint64
}

func openWAV(file *os.File, rf64 bool) (*source, error) {
	data := make([]byte, 12)
	if _, err := file.ReadAt(data, 0); err != nil {
		return nil, err
	}
	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}
	riffSize := uint64(binary.LittleEndian.Uint32(data[4:8]))
	end := int64(8 + riffSize)
	if !rf64 {
		if end < 12 || end > stat.Size() {
			return nil, errors.New("fidelity: RIFF size exceeds file bounds")
		}
	} else {
		end = stat.Size()
	}
	offset := int64(12)
	tag, channels, rate, bits, align, validBits := uint16(0), 0, 0, 0, 0, 0
	var dataOffset int64
	var dataSize, ds64RiffSize, ds64DataSize uint64
	var fmtSeen, dataSeen, ds64Seen bool
	for offset < end {
		if offset+8 > end {
			return nil, errors.New("fidelity: truncated WAV chunk header")
		}
		header := make([]byte, 8)
		if _, err := file.ReadAt(header, offset); err != nil {
			return nil, err
		}
		offset += 8
		length := uint64(binary.LittleEndian.Uint32(header[4:]))
		if string(header[:4]) == "ds64" && rf64 {
			if length < 28 {
				return nil, errors.New("fidelity: short RF64 ds64 chunk")
			}
			body := make([]byte, 28)
			if _, err := file.ReadAt(body, offset); err != nil {
				return nil, err
			}
			ds64RiffSize = binary.LittleEndian.Uint64(body[:8])
			ds64DataSize = binary.LittleEndian.Uint64(body[8:16])
			end = int64(8 + ds64RiffSize)
			if end < offset || end > stat.Size() {
				return nil, errors.New("fidelity: RF64 size exceeds file bounds")
			}
			if length > uint64(end-offset) {
				return nil, io.ErrUnexpectedEOF
			}
			ds64Seen = true
		}
		if string(header[:4]) == "data" && rf64 && length == 0xffffffff {
			if !ds64Seen {
				return nil, errors.New("fidelity: RF64 data size precedes ds64")
			}
			length = ds64DataSize
		}
		if length > uint64(end-offset) {
			return nil, io.ErrUnexpectedEOF
		}
		switch string(header[:4]) {
		case "fmt ":
			if length < 16 || length > 64 {
				return nil, errors.New("fidelity: invalid WAV fmt chunk")
			}
			body := make([]byte, length)
			if _, err := file.ReadAt(body, offset); err != nil {
				return nil, err
			}
			tag = binary.LittleEndian.Uint16(body)
			channels = int(binary.LittleEndian.Uint16(body[2:]))
			rate = int(binary.LittleEndian.Uint32(body[4:]))
			align = int(binary.LittleEndian.Uint16(body[12:]))
			bits = int(binary.LittleEndian.Uint16(body[14:]))
			validBits = bits
			if tag == 0xfffe {
				if length < 40 {
					return nil, errors.New("fidelity: short WAVE_FORMAT_EXTENSIBLE")
				}
				validBits = int(binary.LittleEndian.Uint16(body[18:]))
				tag = binary.LittleEndian.Uint16(body[24:])
			}
			fmtSeen = true
		case "data":
			if dataSeen {
				return nil, errors.New("fidelity: multiple WAV data chunks")
			}
			dataOffset, dataSize, dataSeen = offset, length, true
		}
		padded := length + length&1
		if padded > uint64(end-offset) {
			return nil, errors.New("fidelity: missing WAV chunk padding")
		}
		offset += int64(padded)
	}
	if rf64 && !ds64Seen || !fmtSeen || !dataSeen {
		return nil, errors.New("fidelity: incomplete WAV container")
	}
	if tag != 1 && tag != 3 || tag == 1 && bits != 8 && bits != 16 && bits != 24 && bits != 32 || tag == 3 && bits != 32 && bits != 64 {
		return nil, fmt.Errorf("%w: WAV encoding tag=%#x bits=%d", ErrUnsupportedSource, tag, bits)
	}
	if channels < 1 || channels > 32 || rate < 1 || bits < 1 || validBits < 1 || validBits > bits || align != channels*((bits+7)/8) {
		return nil, errors.New("fidelity: invalid WAV format")
	}
	if dataSize == 0 || dataSize%uint64(align) != 0 {
		return nil, errors.New("fidelity: incomplete or unaligned WAV data")
	}
	encoding := fmt.Sprintf("pcm-%d", validBits)
	if tag == 3 {
		encoding = fmt.Sprintf("float-%d", bits)
	}
	w := &wavSource{data: io.NewSectionReader(file, dataOffset, int64(dataSize)), align: align, width: (bits + 7) / 8, bits: bits, float: tag == 3, unsigned: tag == 1 && bits == 8, validBits: validBits, remaining: dataSize, total: dataSize}
	frames := dataSize / uint64(align)
	nominalBits := bits
	if tag == 1 {
		nominalBits = validBits
	}
	return &source{encoding: encoding, rate: rate, channels: channels, bits: nominalBits, frames: frames, wav: w}, nil
}

func (w *wavSource) read(s *source) (pcmBlock, error) {
	if w.remaining == 0 {
		return pcmBlock{}, io.EOF
	}
	bytes := min(w.remaining, uint64(blockFrames*w.align))
	raw := make([]byte, bytes)
	if _, err := io.ReadFull(w.data, raw); err != nil {
		return pcmBlock{}, err
	}
	frames := int(bytes / uint64(w.align))
	values := frames * s.channels
	if w.float {
		s.floats = make([]float64, values)
	} else {
		s.ints = make([]int32, values)
	}
	for frame := 0; frame < frames; frame++ {
		for channel := 0; channel < s.channels; channel++ {
			b := raw[frame*w.align+channel*w.width:]
			index := frame*s.channels + channel
			if w.float && w.bits == 64 {
				value := math.Float64frombits(binary.LittleEndian.Uint64(b))
				if math.IsNaN(value) || math.IsInf(value, 0) {
					return pcmBlock{}, errors.New("fidelity: non-finite floating-point sample")
				}
				s.floats[index] = value
			} else if w.float {
				value := math.Float32frombits(binary.LittleEndian.Uint32(b))
				if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
					return pcmBlock{}, errors.New("fidelity: non-finite floating-point sample")
				}
				s.floats[index] = float64(value)
			} else {
				if padding := w.bits - w.validBits; padding > 0 {
					var raw uint32
					switch w.width {
					case 1:
						raw = uint32(b[0])
					case 2:
						raw = uint32(binary.LittleEndian.Uint16(b))
					case 3:
						raw = uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16
					case 4:
						raw = binary.LittleEndian.Uint32(b)
					}
					if raw&uint32((uint64(1)<<padding)-1) != 0 {
						return pcmBlock{}, errors.New("fidelity: nonzero WAV valid-bit padding")
					}
				}
				s.ints[index] = integerSample(b, w.bits, w.unsigned)
			}
		}
	}
	w.remaining -= bytes
	w.readBytes += bytes
	return pcmBlock{ints: s.ints, floats: s.floats, frames: frames, progress: float64(w.readBytes) / float64(w.total)}, nil
}

func integerSample(b []byte, bits int, unsigned bool) int32 {
	switch (bits + 7) / 8 {
	case 1:
		v := int32(b[0])
		if unsigned {
			v -= 128
		}
		return v << 24
	case 2:
		return int32(int16(binary.LittleEndian.Uint16(b))) << 16
	case 3:
		v := int32(uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16)
		if v&0x800000 != 0 {
			v |= ^0xffffff
		}
		return v << 8
	default:
		return int32(binary.LittleEndian.Uint32(b))
	}
}

type countedReader struct {
	reader io.Reader
	n      int64
}

func (r *countedReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.n += int64(n)
	return n, err
}

type flacSource struct {
	stream       *flac.Stream
	md5          hash.Hash
	input        *countedReader
	buffered     *bufio.Reader
	frameBytes   int64
	frameStart   int64
	maxFrameSize uint32
	minFrameSize uint32
	actualRate   int
	actualBits   int
	actualChans  int
}

func openFLAC(file *os.File) (*source, error) {
	if err := validateFLACMetadata(file); err != nil {
		return nil, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	counter := &countedReader{reader: file}
	buffered := bufio.NewReader(counter)
	stream, err := flac.New(buffered)
	if err != nil {
		return nil, err
	}
	info := stream.Info
	if info.NChannels < 1 || info.NChannels > 8 || info.SampleRate == 0 || info.BitsPerSample < 4 || info.BitsPerSample > 32 {
		stream.Close()
		return nil, errors.New("fidelity: invalid FLAC STREAMINFO")
	}
	if info.SampleRate > 655350 || info.BitsPerSample == 15 || info.BitsPerSample > 24 {
		stream.Close()
		return nil, fmt.Errorf("%w: FLAC sample rate=%d Hz or %d-bit samples", ErrUnsupportedSource, info.SampleRate, info.BitsPerSample)
	}
	consumed := counter.n - int64(buffered.Buffered())
	return &source{encoding: "flac", rate: int(info.SampleRate), channels: int(info.NChannels), bits: int(info.BitsPerSample), frames: info.NSamples, flacMD5: info.MD5sum, hasMD5: true, flac: &flacSource{stream: stream, md5: md5.New(), input: counter, buffered: buffered, frameBytes: consumed, frameStart: consumed, maxFrameSize: info.FrameSizeMax, minFrameSize: info.FrameSizeMin}}, nil
}

func validateFLACMetadata(file *os.File) error {
	stat, err := file.Stat()
	if err != nil {
		return err
	}
	header := make([]byte, 4)
	if _, err := file.ReadAt(header, 0); err != nil {
		return err
	}
	if string(header) != "fLaC" {
		return errors.New("fidelity: invalid FLAC signature")
	}
	offset, first := int64(4), true
	for {
		if offset+4 > stat.Size() {
			return io.ErrUnexpectedEOF
		}
		if _, err := file.ReadAt(header, offset); err != nil {
			return err
		}
		last, kind, length := header[0]&0x80 != 0, header[0]&0x7f, int64(header[1])<<16|int64(header[2])<<8|int64(header[3])
		offset += 4
		if length > stat.Size()-offset {
			return io.ErrUnexpectedEOF
		}
		if first {
			if kind != 0 || length != 34 {
				return errors.New("fidelity: first FLAC metadata block must be a 34-byte STREAMINFO")
			}
			first = false
		} else if kind == 0 {
			return errors.New("fidelity: duplicate FLAC STREAMINFO metadata block")
		}
		if kind == 4 {
			body := make([]byte, length)
			if _, err := file.ReadAt(body, offset); err != nil {
				return err
			}
			if err := validateVorbisComment(body); err != nil {
				return err
			}
		}
		offset += length
		if last {
			return nil
		}
	}
}

func validateVorbisComment(body []byte) error {
	if len(body) < 8 {
		return errors.New("fidelity: truncated FLAC Vorbis comment")
	}
	position := 4 + int(binary.LittleEndian.Uint32(body[:4]))
	if position < 4 || position+4 > len(body) {
		return errors.New("fidelity: invalid FLAC Vorbis comment vendor length")
	}
	count := uint64(binary.LittleEndian.Uint32(body[position : position+4]))
	position += 4
	if count > uint64((len(body)-position)/4) {
		return errors.New("fidelity: FLAC Vorbis comment declares more tags than its block contains")
	}
	for range count {
		if position+4 > len(body) {
			return errors.New("fidelity: truncated FLAC Vorbis comment tag length")
		}
		length := uint64(binary.LittleEndian.Uint32(body[position : position+4]))
		position += 4
		if length > uint64(len(body)-position) {
			return errors.New("fidelity: FLAC Vorbis comment tag exceeds its block")
		}
		tag := body[position : position+int(length)]
		position += int(length)
		separator := bytes.IndexByte(tag, '=')
		if separator <= 0 {
			return errors.New("fidelity: empty FLAC Vorbis comment tag name")
		}
		for _, b := range tag[:separator] {
			if b < 0x20 || b > 0x7d {
				return errors.New("fidelity: invalid FLAC Vorbis comment field name")
			}
		}
		if !utf8.Valid(tag[separator+1:]) || bytes.IndexByte(tag[separator+1:], 0) >= 0 {
			return errors.New("fidelity: invalid FLAC Vorbis comment value encoding")
		}
	}
	if position != len(body) {
		return errors.New("fidelity: trailing data in FLAC Vorbis comment block")
	}
	return nil
}

func hashFLACFrame(f *frame.Frame, digest hash.Hash, streamBits int) {
	if f.BitsPerSample == 0 {
		f.BitsPerSample = uint8(streamBits)
	}
	f.Hash(digest)
}

func (f *flacSource) read(s *source) (pcmBlock, error) {
	f.frameStart = f.frameBytes
	frame, err := f.stream.ParseNext()
	f.frameBytes = f.input.n - int64(f.buffered.Buffered())
	if err == io.EOF {
		return pcmBlock{}, io.EOF
	}
	if err != nil {
		return pcmBlock{}, err
	}
	if len(frame.Subframes) != s.channels || len(frame.Subframes) == 0 {
		if f.actualChans != 0 {
			return pcmBlock{}, fmt.Errorf("%w: FLAC channel count changes mid-stream", ErrUnsupportedSource)
		}
		return pcmBlock{}, fmt.Errorf("fidelity: FLAC frame channel count=%d, STREAMINFO=%d", len(frame.Subframes), s.channels)
	}
	if frame.SampleRate != 0 && int(frame.SampleRate) != s.rate || frame.BitsPerSample != 0 && int(frame.BitsPerSample) != s.bits {
		if f.actualRate != 0 {
			return pcmBlock{}, fmt.Errorf("%w: FLAC sample format changes mid-stream", ErrUnsupportedSource)
		}
		return pcmBlock{}, errors.New("fidelity: FLAC frame sample format disagrees with STREAMINFO")
	}
	if int(frame.BlockSize) > int(f.stream.Info.BlockSizeMax) {
		return pcmBlock{}, fmt.Errorf("fidelity: FLAC frame block size=%d exceeds STREAMINFO maximum=%d", frame.BlockSize, f.stream.Info.BlockSizeMax)
	}
	frameBytes := f.frameBytes - f.frameStart
	if f.maxFrameSize != 0 && frameBytes > int64(f.maxFrameSize) || f.minFrameSize != 0 && frameBytes < int64(f.minFrameSize) {
		return pcmBlock{}, fmt.Errorf("fidelity: FLAC frame size=%d outside STREAMINFO range %d..%d", frameBytes, f.minFrameSize, f.maxFrameSize)
	}
	f.actualRate, f.actualBits, f.actualChans = s.rate, s.bits, s.channels
	frames := len(frame.Subframes[0].Samples)
	for _, subframe := range frame.Subframes[1:] {
		if len(subframe.Samples) != frames {
			return pcmBlock{}, errors.New("fidelity: FLAC subframe sample counts differ")
		}
	}
	s.ints = make([]int32, frames*s.channels)
	for i := 0; i < frames; i++ {
		for channel, subframe := range frame.Subframes {
			value := subframe.Samples[i]
			shift := uint(32 - s.bits)
			if value < 0 {
				masked := int64(uint64(value) & ((uint64(1) << s.bits) - 1))
				value = int32(masked - int64(uint64(1)<<s.bits))
			}
			s.ints[i*s.channels+channel] = int32(value) << shift
		}
	}
	if s.bits <= 24 {
		hashFLACFrame(frame, f.md5, s.bits)
	}
	progress := float64(frame.SampleNumber()+uint64(frames)) / float64(max(1, s.frames))
	return pcmBlock{ints: s.ints, frames: frames, progress: min(1, progress)}, nil
}
