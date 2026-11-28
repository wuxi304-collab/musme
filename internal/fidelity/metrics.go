package fidelity

import (
	"math"
	"sort"
)

type peakValue struct {
	value float64
	set   bool
}

func (p *peakValue) add(value float64) {
	if math.Abs(value) > p.value || !p.set {
		p.value, p.set = math.Abs(value), true
	}
}

func (p *peakValue) report() *float64 {
	if !p.set || p.value == 0 {
		return nil
	}
	value := 20 * math.Log10(p.value)
	return &value
}

type biquad struct {
	b0, b1, b2, a1, a2 float64
	z1, z2             float64
}

func newBiquad(kind string, rate float64) biquad {
	var f0, q float64
	if kind == "shelf" {
		f0, q = 1681.974450955533, 0.7071752369554196
	} else {
		f0, q = 38.13547087602444, 0.5003270373238773
	}
	k := math.Tan(math.Pi * f0 / rate)
	if kind == "shelf" {
		vh := math.Pow(10, 3.999843853973347/20)
		vb := math.Pow(vh, 0.4996667741545416)
		a0 := 1 + k/q + k*k
		return biquad{
			b0: (vh + vb*k/q + k*k) / a0,
			b1: 2 * (k*k - vh) / a0,
			b2: (vh - vb*k/q + k*k) / a0,
			a1: 2 * (k*k - 1) / a0,
			a2: (1 - k/q + k*k) / a0,
		}
	}
	a0 := 1 + k/q + k*k
	return biquad{b0: 1, b1: -2, b2: 1, a1: 2 * (k*k - 1) / a0, a2: (1 - k/q + k*k) / a0}
}

func (b *biquad) process(value float64) float64 {
	out := b.b0*value + b.z1
	b.z1 = b.b1*value - b.a1*out + b.z2
	b.z2 = b.b2*value - b.a2*out
	return out
}

type spectral struct {
	size      int
	window    []float64
	power     []float64
	real      []float64
	imag      []float64
	frames    int
	maxFrames int
}

func newSpectral() *spectral {
	const size = 4096
	s := &spectral{size: size, window: make([]float64, size), power: make([]float64, size/2+1), real: make([]float64, size), imag: make([]float64, size), maxFrames: 512}
	for i := range s.window {
		s.window[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(size-1))
	}
	return s
}

func (s *spectral) add(mono []float64, stride int) {
	if len(mono) < s.size || s.frames >= s.maxFrames {
		return
	}
	for i := 0; i < s.size; i++ {
		s.real[i], s.imag[i] = mono[i*stride]*s.window[i], 0
	}
	fft(s.real, s.imag, false)
	for i := range s.power {
		s.power[i] += s.real[i]*s.real[i] + s.imag[i]*s.imag[i]
	}
	s.frames++
}

func (s *spectral) report(rate int) *float64 {
	if s.frames == 0 {
		return nil
	}
	total := 0.0
	for _, value := range s.power[1:] {
		total += value
	}
	return s.rolloff(total, rate)
}

func (s *spectral) rolloff(total float64, rate int) *float64 {
	if total == 0 {
		return nil
	}
	target, cumulative := total*0.999, 0.0
	for i := 1; i < len(s.power); i++ {
		cumulative += s.power[i]
		if cumulative >= target {
			hz := float64(i) * float64(rate) / float64(s.size)
			return &hz
		}
	}
	hz := float64(rate) / 2
	return &hz
}

func (s *spectral) provenance(rate int) (upsampling, lossy *bool) {
	if s.frames == 0 {
		return nil, nil
	}
	total := 0.0
	for _, value := range s.power[1:] {
		total += value
	}
	if total == 0 {
		return nil, nil
	}
	if rate >= 88200 {
		value := s.band(total, rate, 0.25, 0.5) < 1e-6 && s.band(total, rate, 0.02, 0.25) > 0.2
		upsampling = &value
	}
	if rate <= 48000 {
		value := s.band(total, rate, 0.44, 0.5) < 1e-7 && s.band(total, rate, 0.36, 0.44) > 0.01
		lossy = &value
	}
	return upsampling, lossy
}

func (s *spectral) band(total float64, rate int, low, high float64) float64 {
	energy := 0.0
	for i := 1; i < len(s.power); i++ {
		frequency := float64(i) / float64(s.size)
		if frequency >= low && frequency < high {
			energy += s.power[i]
		}
	}
	return energy / total
}

func fft(real, imag []float64, inverse bool) {
	n := len(real)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for j&bit != 0 {
			j ^= bit
			bit >>= 1
		}
		j ^= bit
		if i < j {
			real[i], real[j], imag[i], imag[j] = real[j], real[i], imag[j], imag[i]
		}
	}
	for length := 2; length <= n; length <<= 1 {
		angle := 2 * math.Pi / float64(length)
		if inverse {
			angle = -angle
		}
		stepR, stepI := math.Cos(angle), math.Sin(angle)
		for start := 0; start < n; start += length {
			wR, wI := 1.0, 0.0
			for i := 0; i < length/2; i++ {
				u, v := start+i, start+i+length/2
				r := real[v]*wR - imag[v]*wI
				im := real[v]*wI + imag[v]*wR
				real[v], imag[v] = real[u]-r, imag[u]-im
				real[u], imag[u] = real[u]+r, imag[u]+im
				wR, wI = wR*stepR-wI*stepI, wR*stepI+wI*stepR
			}
		}
	}
	if inverse {
		for i := range real {
			real[i] /= float64(n)
			imag[i] /= float64(n)
		}
	}
}

type metrics struct {
	rate, channels  int
	shelf, highpass []biquad
	peak, truePeak  peakValue
	sumSquares      float64
	samples         uint64
	blockSquares    float64
	blockSamples    int
	blockEnergies   []float64
	shortEnergies   []float64
	shortSum        float64
	shortCount      int
	spectrum        *spectral
	tpHistory       [][]float64
	tpPosition      []int
	tpFilters       [4][]float64
}

func newMetrics(rate, channels int) *metrics {
	m := &metrics{rate: rate, channels: channels, spectrum: newSpectral()}
	m.shelf = make([]biquad, channels)
	m.highpass = make([]biquad, channels)
	for channel := range channels {
		m.shelf[channel] = newBiquad("shelf", float64(rate))
		m.highpass[channel] = newBiquad("highpass", float64(rate))
	}
	for phase := range m.tpFilters {
		m.tpFilters[phase] = truePeakFilter(phase)
	}
	m.tpHistory = make([][]float64, channels)
	m.tpPosition = make([]int, channels)
	for channel := range channels {
		m.tpHistory[channel] = make([]float64, 16)
	}
	return m
}

func truePeakFilter(phase int) []float64 {
	const taps = 49
	coefficients := make([]float64, 0, (taps+3)/4)
	for j := phase; j < taps; j += 4 {
		m := float64(j) - float64(taps-1)/2
		sinc := 1.0
		if m != 0 {
			sinc = math.Sin(math.Pi*m/4) / (math.Pi * m / 4)
		}
		window := 0.5 * (1 - math.Cos(2*math.Pi*float64(j)/float64(taps-1)))
		coefficients = append(coefficients, sinc*window)
	}
	return coefficients
}

func (m *metrics) add(values []float64, frames int) {
	mono := make([]float64, frames)
	for frame := 0; frame < frames; frame++ {
		channelEnergy := 0.0
		monoValue := 0.0
		frameSquares := 0.0
		for channel := 0; channel < m.channels; channel++ {
			value := values[frame*m.channels+channel] / float64(int64(1)<<31)
			m.peak.add(value)
			m.truePeak.add(value)
			monoValue += value
			filtered := m.highpass[channel].process(m.shelf[channel].process(value))
			channelEnergy += filtered * filtered
			frameSquares += value * value
		}
		mono[frame] = monoValue / float64(m.channels)
		m.sumSquares += frameSquares
		m.samples++
		m.blockSquares += channelEnergy
		m.blockSamples++
		if m.blockSamples == m.rate/10 {
			m.blockEnergies = append(m.blockEnergies, m.blockSquares/float64(m.blockSamples))
			m.blockSquares, m.blockSamples = 0, 0
		}
	}
	m.spectrum.add(mono, 1)
	m.addTruePeak(values)
}

func (m *metrics) finishTruePeak() {
	m.addTruePeak(make([]float64, 12*m.channels))
}

func (m *metrics) addTruePeak(values []float64) {
	for frame := 0; frame < len(values)/m.channels; frame++ {
		for channel := 0; channel < m.channels; channel++ {
			value := values[frame*m.channels+channel]
			history := m.tpHistory[channel]
			history[m.tpPosition[channel]] = value
			m.tpPosition[channel]++
			if m.tpPosition[channel] == len(history) {
				m.tpPosition[channel] = 0
			}
			for _, filter := range m.tpFilters {
				sum := 0.0
				for tap, coefficient := range filter {
					index := m.tpPosition[channel] - 1 - tap
					for index < 0 {
						index += len(history)
					}
					for index >= len(history) {
						index -= len(history)
					}
					sum += history[index] * coefficient
				}
				m.truePeak.add(sum / float64(int64(1)<<31))
			}
		}
	}
}

func (m *metrics) loudness() (*float64, *float64, *float64) {
	if len(m.blockEnergies) == 0 {
		return nil, nil, nil
	}
	for start := 0; start+30 <= len(m.blockEnergies); start++ {
		sum := 0.0
		for _, energy := range m.blockEnergies[start : start+30] {
			sum += energy
		}
		m.shortEnergies = append(m.shortEnergies, sum/30)
	}
	integratedBlocks := make([]float64, 0, max(0, len(m.blockEnergies)-3))
	for i := 0; i+4 <= len(m.blockEnergies); i++ {
		integratedBlocks = append(integratedBlocks, meanEnergy(m.blockEnergies[i:i+4]))
	}
	absEnergies := make([]float64, 0)
	for _, energy := range integratedBlocks {
		if energy > 0 {
			loudness := -0.691 + 10*math.Log10(energy)
			if loudness >= -70 {
				absEnergies = append(absEnergies, energy)
			}
		}
	}
	var integrated *float64
	if len(absEnergies) > 0 {
		mean := meanEnergy(absEnergies)
		relative := -0.691 + 10*math.Log10(mean) - 10
		gated, gatedCount := 0.0, 0
		for _, energy := range absEnergies {
			if -0.691+10*math.Log10(energy) >= relative {
				gated += energy
				gatedCount++
			}
		}
		value := -0.691 + 10*math.Log10(mean)
		if gatedCount > 0 {
			value = -0.691 + 10*math.Log10(gated/float64(gatedCount))
		}
		integrated = &value
	}
	var lra *float64
	if len(m.shortEnergies) >= 2 {
		threshold := -0.691 + 10*math.Log10(meanEnergy(m.shortEnergies)) - 20
		values := make([]float64, 0)
		for _, energy := range m.shortEnergies {
			if -0.691+10*math.Log10(energy) >= threshold {
				values = append(values, -0.691+10*math.Log10(energy))
			}
		}
		if len(values) >= 2 {
			sort.Float64s(values)
			value := percentile(values, 0.95) - percentile(values, 0.10)
			lra = &value
		}
	}
	var dynamic *float64
	if m.samples > 0 && m.sumSquares > 0 && m.peak.set && m.peak.value > 0 {
		value := 20*math.Log10(m.peak.value) - 10*math.Log10(m.sumSquares/float64(m.samples*uint64(m.channels)))
		dynamic = &value
	}
	return integrated, lra, dynamic
}

func meanEnergy(values []float64) float64 {
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	return sum / float64(len(values))
}

func percentile(sorted []float64, fraction float64) float64 {
	position := fraction * float64(len(sorted)-1)
	lower := int(position)
	upper := min(lower+1, len(sorted)-1)
	return sorted[lower] + (sorted[upper]-sorted[lower])*(position-float64(lower))
}

func (m *metrics) findings() []Finding {
	findings := []Finding{}
	if m.truePeak.set && 20*math.Log10(m.truePeak.value) > -0.1 {
		findings = append(findings, Finding{"true_peak_near_full_scale", "INFO", "interpolated peak is within 0.1 dBFS of full scale"})
	}
	return findings
}
