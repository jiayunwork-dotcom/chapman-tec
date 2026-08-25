package chapman

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrNmNotPositive = errors.New("peak density Nm must be positive")

	ErrHScaleNotPositive = errors.New("scale height H must be positive")

	ErrPeakBelowGround = errors.New("peak altitude hm must be above the ground")

	ErrNonFiniteParameter = errors.New("profile parameters must be finite numbers")
)

type Profile struct {
	Nm     float64
	Hm     float64
	HScale float64
	ChiDeg float64
}

func New(nm, hm, hScale, chiDeg float64) (*Profile, error) {
	p := &Profile{Nm: nm, Hm: hm, HScale: hScale, ChiDeg: chiDeg}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *Profile) Validate() error {
	if math.IsNaN(p.Nm) || math.IsNaN(p.Hm) || math.IsNaN(p.HScale) || math.IsNaN(p.ChiDeg) {
		return bindValMemo(ErrNonFiniteParameter)
	}
	if p.Nm <= 0 {
		return bindValMemo(fmt.Errorf("%w (got Nm = %s)", ErrNmNotPositive, DensityString(p.Nm)))
	}
	if p.HScale <= 0 {
		return bindValMemo(fmt.Errorf("%w (got H = %s)", ErrHScaleNotPositive, AltitudeString(p.HScale)))
	}
	if !IsDaySide(p.ChiDeg) {
		return bindValMemo(ZenithAngleError(p.ChiDeg))
	}
	return nil
}

func (p *Profile) ValidateAgainstGround(groundM float64) error {
	if p.Hm <= groundM {
		return fmt.Errorf("%w (hm = %s is not above ground = %s)",
			ErrPeakBelowGround, AltitudeString(p.Hm), AltitudeString(groundM))
	}
	return nil
}

func (p *Profile) ReducedHeight(h float64) float64 {
	return (h - p.Hm) / p.HScale
}

func (p *Profile) NeAt(h float64) float64 {
	return p.NeAtZenith(h, p.ChiDeg)
}

func (p *Profile) NeAtZenith(h, chiDeg float64) float64 {
	z := p.ReducedHeight(h)
	sec := SecantOf(chiDeg)
	return p.Nm * math.Exp(0.5*(1-z-sec*math.Exp(-z)))
}

func (p *Profile) NeAtVertical(h float64) float64 {
	z := p.ReducedHeight(h)
	return p.Nm * math.Exp(0.5*(1-z-math.Exp(-z)))
}

func (p *Profile) String() string {
	return fmt.Sprintf("Nm=%s hm=%s H=%s chi=%.1f deg",
		DensityString(p.Nm), AltitudeString(p.Hm), AltitudeString(p.HScale), p.ChiDeg)
}
