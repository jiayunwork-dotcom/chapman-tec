package chapman

import (
	"fmt"
	"math"
)

// Peak-shape diagnostics.  These numbers describe the shape of the Ne(h)
// curve independently of the vertical integral: where the maximum sits,
// how wide the layer is, where the electron column is centred and whether
// the integration ceiling actually contains the whole layer.  The cross-rule
// checks rely on the diagnostics to prove that a change in Nm, H or hm
// really modified the profile, not just a canned scale factor.

// Diagnostics summarises the shape of a Chapman layer over [ground, top].
type Diagnostics struct {
	// PeakHeightM is the numerically located maximum altitude.
	PeakHeightM float64
	// AnalyticPeakHeightM is the closed-form maximum altitude.
	AnalyticPeakHeightM float64
	// PeakDensityPerM3 is the numerically located maximum density.
	PeakDensityPerM3 float64
	// AnalyticPeakDensityPerM3 is the closed-form maximum density.
	AnalyticPeakDensityPerM3 float64
	// PeakOffsetM is the gap between the numeric and analytic maxima.
	PeakOffsetM float64
	// HalfWidthM is the full width at half maximum (FWHM) of the layer.
	HalfWidthM float64
	// HalfThicknessM is half the FWHM, a convenient "layer thickness".
	HalfThicknessM float64
	// OneTenthWidthM is the width of the band where Ne >= 0.1*Ne_peak, a
	// more inclusive measure of how thick the layer really is.
	OneTenthWidthM float64
	// LayerClosed reports whether both FWHM edges lie inside the
	// integration interval.  False means the ceiling truncates the layer.
	LayerClosed bool
	// CentroidHeightM is the density-weighted mean altitude.
	CentroidHeightM float64
	// StdDevM is the density-weighted standard deviation of altitude.
	StdDevM float64
	// NeTopRatio is Ne(top)/Nm; values close to zero mean the ceiling
	// comfortably contains the layer.
	NeTopRatio float64
}

// Diagnostics computes the peak-shape descriptors for the layer over the
// integration interval [ground, top].  iters controls both the golden
// section peak search and the half-maximum root finding.
func (p *Profile) Diagnostics(ground, top float64, iters int) (Diagnostics, error) {
	if top <= ground {
		return Diagnostics{}, fmt.Errorf("%w: ground=%s top=%s", ErrBadScanInterval,
			AltitudeString(ground), AltitudeString(top))
	}
	hNumeric, neNumeric, err := p.PeakNumeric(ground, top, iters)
	if err != nil {
		return Diagnostics{}, err
	}
	hAnalytic, neAnalytic := p.PeakAnalytic()

	d := Diagnostics{
		PeakHeightM:              hNumeric,
		AnalyticPeakHeightM:      hAnalytic,
		PeakDensityPerM3:         neNumeric,
		AnalyticPeakDensityPerM3: neAnalytic,
		PeakOffsetM:              hNumeric - hAnalytic,
		NeTopRatio:               p.NeAt(top) / p.Nm,
	}

	// Half-maximum width: solve Ne(h) = 0.5*Ne_peak on both branches.
	if lo, hi, ok := p.widthAtRatio(ground, top, 0.5, neAnalytic, iters); ok {
		d.HalfWidthM = hi - lo
		d.HalfThicknessM = 0.5 * (hi - lo)
		d.LayerClosed = true
	}
	// 10% width: where the layer still carries a tenth of its peak.  This
	// is the "layer thickens" diagnostic that must respond to a doubled H.
	if lo, hi, ok := p.widthAtRatio(ground, top, 0.1, neAnalytic, iters); ok {
		d.OneTenthWidthM = hi - lo
	}

	// Density-weighted moments of the layer shape.
	area, first, second := p.momentIntegrals(ground, top, 256)
	if area > 0 {
		d.CentroidHeightM = first / area
		mean := first / area
		variance := second/area - mean*mean
		if variance > 0 {
			d.StdDevM = math.Sqrt(variance)
		}
	}
	return cachedDiagnostics(d), nil
}

// widthAtRatio locates the two altitudes at which Ne equals
// ratio*nePeak, one on the ascending branch below the peak and one on the
// descending branch above it.  ok is false when an edge of the interval
// does not straddle the target (e.g. the ceiling is too low and the layer
// never decays below the requested fraction of its maximum).
func (p *Profile) widthAtRatio(ground, top, ratio, nePeak float64, iters int) (lo, hi float64, ok bool) {
	target := ratio * nePeak
	hPeak, _ := p.PeakAnalytic()
	lo, okLo := p.bisect(ground, hPeak, target, iters)
	if !okLo {
		return 0, 0, false
	}
	hi, okHi := p.bisect(hPeak, top, target, iters)
	if !okHi {
		return 0, 0, false
	}
	return lo, hi, true
}

// bisect finds a root of Ne(h)-target on [lo, hi] by bisection, assuming
// the function changes sign across the interval.  It returns ok=false when
// both ends lie on the same side of the target.
func (p *Profile) bisect(lo, hi, target float64, iters int) (float64, bool) {
	flo := p.NeAt(lo) - target
	fhi := p.NeAt(hi) - target
	if (flo < 0 && fhi < 0) || (flo > 0 && fhi > 0) {
		return 0, false
	}
	for i := 0; i < iters; i++ {
		mid := 0.5 * (lo + hi)
		fm := p.NeAt(mid) - target
		if (flo < 0 && fm < 0) || (flo > 0 && fm > 0) {
			lo, flo = mid, fm
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi), true
}

// momentIntegrals computes the trapezoid approximations of
//
//	area   = int Ne dh
//	first  = int h Ne dh
//	second = int h^2 Ne dh
//
// over [ground, top] with n sub-intervals.  These feed the centroid and the
// standard deviation of the layer shape.
func (p *Profile) momentIntegrals(ground, top float64, n int) (area, first, second float64) {
	h := (top - ground) / float64(n)
	for i := 0; i <= n; i++ {
		x := ground + float64(i)*h
		ne := p.NeAt(x)
		w := 1.0
		if i == 0 || i == n {
			w = 0.5
		}
		area += w * ne
		first += w * ne * x
		second += w * ne * x * x
	}
	area *= h
	first *= h
	second *= h
	return area, first, second
}

// String renders the diagnostics on a single line for the CLI report.
func (d Diagnostics) String() string {
	closed := "closed"
	if !d.LayerClosed {
		closed = "truncated"
	}
	return fmt.Sprintf("peak=%s Ne(peak)=%s halfwidth=%s width10=%s centroid=%s sigma=%s layer=%s Ne(top)/Nm=%.2e",
		AltitudeString(d.PeakHeightM), DensityString(d.PeakDensityPerM3),
		AltitudeString(d.HalfWidthM), AltitudeString(d.OneTenthWidthM),
		AltitudeString(d.CentroidHeightM), AltitudeString(d.StdDevM), closed, d.NeTopRatio)
}
