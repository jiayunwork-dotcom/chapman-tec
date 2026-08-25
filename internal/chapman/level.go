package chapman

import (
	"fmt"
)

type DensityLevel struct {
	LowerM float64
	UpperM float64
	Found  bool
}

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

func (p *Profile) OnePercentLevel(ground, top float64, iters int) (DensityLevel, error) {
	_, nePeak := p.PeakAnalytic()
	return p.HeightAtDensity(ground, top, 0.01*nePeak, iters)
}

func (l DensityLevel) Span() float64 {
	if !l.Found {
		return 0
	}
	return l.UpperM - l.LowerM
}
