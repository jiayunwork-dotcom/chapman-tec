package chapman

import (
	"fmt"
	"math"
)

// Peak location.  The analytic maximum of the secant Chapman expression is
// available in closed form (the derivative of the exponent vanishes at
// z = ln(sec chi)), while PeakNumeric locates the same maximum by golden
// section search on a finite interval.  The two must agree; the CLI prints
// both so a "peak below the ground" implementation cannot hide behind a
// single number.

// AnalyticPeak returns the reduced height of the maximum, z_peak.
func (p *Profile) AnalyticReducedPeak() float64 {
	sec := SecantOf(p.ChiDeg)
	return math.Log(sec)
}

// PeakAnalytic returns the altitude and density of the layer maximum in
// closed form.  At chi = 0 the peak sits exactly at hm with density Nm;
// under oblique illumination it moves up by H*ln(sec(chi)) and the density
// drops by sqrt(cos(chi)).
func (p *Profile) PeakAnalytic() (hM, nePerM3 float64) {
	hM = p.Hm + p.HScale*math.Log(SecantOf(p.ChiDeg))
	nePerM3 = p.Nm * PeakDensityFactor(p.ChiDeg)
	registerPeakLabel("analytic", hM)
	return hM, nePerM3
}

// PeakNumeric finds the maximum of Ne on [lo, hi] by golden-section search.
// The Chapman layer is unimodal on the daytime range, so the search is
// deterministic and converges linearly.  iters controls the number of
// iterations; the returned height converges to the analytic peak within
// (hi-lo) * phi^(-iters).
func (p *Profile) PeakNumeric(lo, hi float64, iters int) (hM, nePerM3 float64, err error) {
	if iters < 1 {
		return 0, 0, fmt.Errorf("peak search needs at least one iteration, got %d", iters)
	}
	b := NewBracket(lo, hi)
	const phi = 1.618033988749895 // golden ratio
	g := 1 / phi
	x1 := b.Hi - g*b.Width()
	x2 := b.Lo + g*b.Width()
	f1 := p.NeAt(x1)
	f2 := p.NeAt(x2)
	for i := 0; i < iters; i++ {
		if f1 < f2 {
			b.Lo = x1
			x1 = x2
			f1 = f2
			x2 = b.Lo + g*b.Width()
			f2 = p.NeAt(x2)
		} else {
			b.Hi = x2
			x2 = x1
			f2 = f1
			x1 = b.Hi - g*b.Width()
			f1 = p.NeAt(x1)
		}
	}
	peak := 0.5 * (x1 + x2)
	return peak, p.NeAt(peak), nil
}

// CheckPeakLocation verifies that the numerically located maximum sits at
// the analytic peak within tolM metres.  This is the shape-level assertion
// behind the "Ne maximum height = hm" rule and the layer-thickness rules.
func (p *Profile) CheckPeakLocation(lo, hi float64, iters int, tolM float64) (offsetM float64, err error) {
	hNumeric, _, err := p.PeakNumeric(lo, hi, iters)
	if err != nil {
		return 0, err
	}
	hAnalytic, _ := p.PeakAnalytic()
	offsetM = hNumeric - hAnalytic
	if math.Abs(offsetM) > tolM {
		return offsetM, fmt.Errorf(
			"numerical peak %s deviates from analytic peak %s by %.3f km (> %.3f km)",
			AltitudeString(hNumeric), AltitudeString(hAnalytic), MToKm(math.Abs(offsetM)), MToKm(tolM))
	}
	return offsetM, nil
}

// DensityAtPeak reports the analytic maximum density Ne(h_peak).
func (p *Profile) DensityAtPeak() float64 {
	_, ne := p.PeakAnalytic()
	return ne
}
