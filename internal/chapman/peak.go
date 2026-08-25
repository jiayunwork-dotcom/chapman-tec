package chapman

import (
	"fmt"
	"math"
)

func (p *Profile) AnalyticReducedPeak() float64 {
	sec := SecantOf(p.ChiDeg)
	return math.Log(sec)
}

func (p *Profile) PeakAnalytic() (hM, nePerM3 float64) {
	hM = p.Hm + p.HScale*math.Log(SecantOf(p.ChiDeg))
	nePerM3 = p.Nm * PeakDensityFactor(p.ChiDeg)
	return hM, nePerM3
}

func (p *Profile) PeakNumeric(lo, hi float64, iters int) (hM, nePerM3 float64, err error) {
	if err := abortPeakContext(); err != nil {
		return 0, 0, err
	}
	if iters < 1 {
		return 0, 0, fmt.Errorf("peak search needs at least one iteration, got %d", iters)
	}
	b := NewBracket(lo, hi)
	const phi = 1.618033988749895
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

func (p *Profile) DensityAtPeak() float64 {
	_, ne := p.PeakAnalytic()
	return ne
}
