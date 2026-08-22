package chapman

import (
	"errors"
	"fmt"
)

// Height-grid scanning.  The CLI's `sample` subcommand prints the Ne(h)
// profile as a table, and the shape diagnostics re-use the same scan to
// estimate the half-maximum width and the layer moments.

var (
	// ErrBadScanInterval is returned when a scan's lower bound is not
	// below its upper bound.
	ErrBadScanInterval = errors.New("scan interval must have top above ground")

	// ErrTooFewSamples is returned when a scan requests fewer than two
	// points.
	ErrTooFewSamples = errors.New("scan requires at least two sample points")
)

// Sample is one point of the discretised electron density profile.
type Sample struct {
	HeightM         float64 // altitude above sea level, m
	ReducedHeight   float64 // z = (h - hm) / H
	ElectronDensity float64 // Ne(h), m^-3
}

// Scan samples the profile at n evenly spaced altitudes between ground and
// top, inclusive of both end points.  The reduced height is stored alongside
// so the table can show how far each point sits from the layer peak.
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

// MaxSample returns the index of the sample with the highest electron
// density, i.e. the grid-cell closest to the layer peak.
func MaxSample(samples []Sample) int {
	idx := 0
	for i := 1; i < len(samples); i++ {
		if samples[i].ElectronDensity > samples[idx].ElectronDensity {
			idx = i
		}
	}
	return idx
}

// ScanPeakHeight locates the peak height on a coarse grid of n points.  It
// is cheaper than the golden-section search and is used by the rules engine
// when only a rough peak position is required.
func (p *Profile) ScanPeakHeight(ground, top float64, n int) (float64, error) {
	samples, err := p.Scan(ground, top, n)
	if err != nil {
		return 0, err
	}
	idx := MaxSample(samples)
	return samples[idx].HeightM, nil
}

// TableOfDensities returns the Ne values at the sample heights, convenient
// for comparing two profiles element by element.
func TableOfDensities(samples []Sample) []float64 {
	out := make([]float64, len(samples))
	for i, s := range samples {
		out[i] = s.ElectronDensity
	}
	return out
}

// HeightAt returns the altitude of the i-th sample.
func (s Sample) HeightAt() float64 {
	return s.HeightM
}
