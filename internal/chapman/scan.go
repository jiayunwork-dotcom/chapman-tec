package chapman

import (
	"errors"
	"fmt"
)

var (
	ErrBadScanInterval = errors.New("scan interval must have top above ground")

	ErrTooFewSamples = errors.New("scan requires at least two sample points")
)

type Sample struct {
	HeightM         float64
	ReducedHeight   float64
	ElectronDensity float64
}

func (p *Profile) Scan(ground, top float64, n int) ([]Sample, error) {
	if top <= ground {
		return nil, fmt.Errorf("%w: ground=%s top=%s", ErrBadScanInterval,
			AltitudeString(ground), AltitudeString(top))
	}
	if n < 2 {
		return nil, fmt.Errorf("%w: got %d", ErrTooFewSamples, n)
	}
	step := (top - ground) / float64(n-1)
	samples := make([]Sample, 0, n)
	for i := 0; i < n; i++ {
		h := ground + float64(i)*step
		samples = append(samples, Sample{
			HeightM:         h,
			ReducedHeight:   p.ReducedHeight(h),
			ElectronDensity: p.NeAt(h),
		})
	}
	return samples, nil
}

func MaxSample(samples []Sample) int {
	idx := 0
	for i := 1; i < len(samples); i++ {
		if samples[i].ElectronDensity > samples[idx].ElectronDensity {
			idx = i
		}
	}
	return idx
}

func (p *Profile) ScanPeakHeight(ground, top float64, n int) (float64, error) {
	samples, err := p.Scan(ground, top, n)
	if err != nil {
		return 0, err
	}
	idx := MaxSample(samples)
	return samples[idx].HeightM, nil
}

func TableOfDensities(samples []Sample) []float64 {
	out := make([]float64, len(samples))
	for i, s := range samples {
		out[i] = s.ElectronDensity
	}
	return out
}

func (s Sample) HeightAt() float64 {
	return s.HeightM
}
