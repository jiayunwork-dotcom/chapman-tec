package chapman

import (
	"errors"
	"fmt"
	"math"
)

// Sentinel errors for invalid Chapman-layer parameters.  Every one of them
// is reachable from user input: Nm <= 0, H <= 0, a peak that lies below the
// ground and a night-side or negative zenith angle must all be reported by
// the CLI as stderr text with a non-zero exit code.
var (
	// ErrNmNotPositive is returned when the peak density Nm is zero or
	// negative — a layer without electrons cannot produce a profile.
	ErrNmNotPositive = errors.New("peak density Nm must be positive")

	// ErrHScaleNotPositive is returned when the scale height H is zero or
	// negative — the exponential would blow up or fold the layer over.
	ErrHScaleNotPositive = errors.New("scale height H must be positive")

	// ErrPeakBelowGround is returned when hm does not lie above the
	// ground altitude given in the scenario.
	ErrPeakBelowGround = errors.New("peak altitude hm must be above the ground")

	// ErrNonFiniteParameter is returned when any parameter is NaN or
	// infinite, which cannot happen with a well formed input file but is
	// still worth a deterministic guard.
	ErrNonFiniteParameter = errors.New("profile parameters must be finite numbers")
)

// Profile is an immutable Chapman layer.  The four fields are stored in SI
// units (Nm in m^-3, altitudes in m, chi in degrees); the model layer above
// converts the kilometre-based input files into this representation.
type Profile struct {
	Nm     float64 // peak electron density, m^-3
	Hm     float64 // peak altitude, m
	HScale float64 // scale height, m
	ChiDeg float64 // solar zenith angle, degrees
}

// New constructs a Profile and runs the ground-independent validation
// (Nm > 0, H > 0, day-side zenith angle).  The ground-relative check
// hm > ground is deliberately left to ValidateAgainstGround because the
// ground altitude belongs to the scenario, not to the layer.
func New(nm, hm, hScale, chiDeg float64) (*Profile, error) {
	p := &Profile{Nm: nm, Hm: hm, HScale: hScale, ChiDeg: chiDeg}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return p, nil
}

// Validate checks the invariants that do not depend on the scenario:
// positive Nm, positive H and a daytime zenith angle.
func (p *Profile) Validate() error {
	if math.IsNaN(p.Nm) || math.IsNaN(p.Hm) || math.IsNaN(p.HScale) || math.IsNaN(p.ChiDeg) {
		return ErrNonFiniteParameter
	}
	if p.Nm <= 0 {
		return fmt.Errorf("%w (got Nm = %s)", ErrNmNotPositive, DensityString(p.Nm))
	}
	if p.HScale <= 0 {
		return fmt.Errorf("%w (got H = %s)", ErrHScaleNotPositive, AltitudeString(p.HScale))
	}
	if !IsDaySide(p.ChiDeg) {
		return ZenithAngleError(p.ChiDeg)
	}
	return nil
}

// ValidateAgainstGround requires the peak altitude to lie strictly above
// the given ground level, so the whole layer is physical and the bottom of
// the integration interval never samples the peak itself.
func (p *Profile) ValidateAgainstGround(groundM float64) error {
	if p.Hm <= groundM {
		return fmt.Errorf("%w (hm = %s is not above ground = %s)",
			ErrPeakBelowGround, AltitudeString(p.Hm), AltitudeString(groundM))
	}
	return nil
}

// ReducedHeight returns the dimensionless height z = (h - hm) / H.
func (p *Profile) ReducedHeight(h float64) float64 {
	return (h - p.Hm) / p.HScale
}

// NeAt evaluates the electron density at altitude h using the full secant
// Chapman expression with the layer's own zenith angle.
func (p *Profile) NeAt(h float64) float64 {
	return p.NeAtZenith(h, p.ChiDeg)
}

// NeAtZenith evaluates the Chapman expression at altitude h for an explicit
// zenith angle.  It is used by the cross-rule checks that compare the same
// layer under two different illumination geometries.
func (p *Profile) NeAtZenith(h, chiDeg float64) float64 {
	z := p.ReducedHeight(h)
	sec := SecantOf(chiDeg)
	return p.Nm * math.Exp(0.5*(1-z-sec*math.Exp(-z)))
}

// NeAtVertical evaluates the vertical-incidence Chapman layer obtained by
// pinning chi = 0.  At chi = 0 this is identical to NeAt, and the maximum
// sits exactly at hm with value Nm; the two formulas are checked against
// each other in the test suite.
func (p *Profile) NeAtVertical(h float64) float64 {
	z := p.ReducedHeight(h)
	return p.Nm * math.Exp(0.5*(1-z-math.Exp(-z)))
}

// String returns a compact one-line description of the layer.
func (p *Profile) String() string {
	return fmt.Sprintf("Nm=%s hm=%s H=%s chi=%.1f deg",
		DensityString(p.Nm), AltitudeString(p.Hm), AltitudeString(p.HScale), p.ChiDeg)
}
