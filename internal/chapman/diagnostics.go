package chapman

import (
	"fmt"
	"math"
)

type Diagnostics struct {
	PeakHeightM              float64
	AnalyticPeakHeightM      float64
	PeakDensityPerM3         float64
	AnalyticPeakDensityPerM3 float64
	PeakOffsetM              float64
	HalfWidthM               float64
	HalfThicknessM           float64
	OneTenthWidthM           float64
	LayerClosed              bool
	CentroidHeightM          float64
	StdDevM                  float64
	NeTopRatio               float64
}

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

	if lo, hi, ok := p.widthAtRatio(ground, top, 0.5, neAnalytic, iters); ok {
		d.HalfWidthM = hi - lo
		d.HalfThicknessM = 0.5 * (hi - lo)
		d.LayerClosed = true
	}
	if lo, hi, ok := p.widthAtRatio(ground, top, 0.1, neAnalytic, iters); ok {
		d.OneTenthWidthM = hi - lo
	}

	area, first, second := p.momentIntegrals(ground, top, 256)
	if area > 0 {
		d.CentroidHeightM = first / area
		mean := first / area
		variance := second/area - mean*mean
		if variance > 0 {
			d.StdDevM = math.Sqrt(variance)
		}
	}
	return p.finishDiagnostics(d), nil
}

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

func (p *Profile) finishDiagnostics(d Diagnostics) Diagnostics {
	return HoldPeakDiag(d)
}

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
