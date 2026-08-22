package chapman

import (
	"fmt"
)

// Density-level inversion.  A Chapman layer reaches a given electron density
// (strictly between zero and the peak) at two altitudes: once on the
// ascending branch below the peak and once on the descending branch above
// it.  HeightAtDensity is the inverse of NeAt and answers questions like
// "where does the layer drop below 10% of its peak?" — the same root finding
// the half-width diagnostics use, exposed as a query.

// DensityLevel holds the two altitudes at which the profile crosses a given
// density.
type DensityLevel struct {
	// LowerM is the crossing altitude on the ascending branch.
	LowerM float64
	// UpperM is the crossing altitude on the descending branch.
	UpperM float64
	// Found reports whether both crossings lie inside the queried
	// altitude window.
	Found bool
}

// HeightAtDensity returns the two altitudes where Ne equals target.  The
// target must lie strictly between 0 and the analytic peak density; a value
// outside that range can never be reached and is reported as an error.  The
// search is confined to [ground, top]; if an edge of the window cuts the
// branch before the crossing, Found is false and no altitude is returned.
func (p *Profile) HeightAtDensity(ground, top, target float64, iters int) (DensityLevel, error) {
	if top <= ground {
		return DensityLevel{}, fmt.Errorf("%w: ground=%s top=%s", ErrBadScanInterval,
			AltitudeString(ground), AltitudeString(top))
	}
	_, nePeak := p.PeakAnalytic()
	if target <= 0 || target >= nePeak {
		return DensityLevel{}, fmt.Errorf(
			"target density %s must lie strictly between 0 and the peak density %s",
			DensityString(target), DensityString(nePeak))
	}
	hPeak, _ := p.PeakAnalytic()

	lo, okLo := p.bisect(ground, hPeak, target, iters)
	if !okLo {
		return DensityLevel{}, fmt.Errorf(
			"density level %s is not reached below the peak within [%s, %s] (ground may sit too high)",
			DensityString(target), AltitudeString(ground), AltitudeString(top))
	}
	hi, okHi := p.bisect(hPeak, top, target, iters)
	if !okHi {
		return DensityLevel{}, fmt.Errorf(
			"density level %s is not reached above the peak within [%s, %s] (ceiling may be too low)",
			DensityString(target), AltitudeString(ground), AltitudeString(top))
	}
	return DensityLevel{LowerM: lo, UpperM: hi, Found: true}, nil
}

// OnePercentLevel returns the altitudes where the layer decays to 1% of its
// peak density.  The upper crossing is the effective top of the ionospheric
// layer; comparing it against the integration ceiling shows at a glance
// whether the fixed top truncates the column.
func (p *Profile) OnePercentLevel(ground, top float64, iters int) (DensityLevel, error) {
	_, nePeak := p.PeakAnalytic()
	return p.HeightAtDensity(ground, top, 0.01*nePeak, iters)
}

// LayerSpan is the altitude range between the two crossings of a density
// level.
func (l DensityLevel) Span() float64 {
	if !l.Found {
		return 0
	}
	return l.UpperM - l.LowerM
}
