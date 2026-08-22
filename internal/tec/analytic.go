package tec

import (
	"math"

	"chapman-tec/internal/chapman"
)

// Closed-form reference values.  The full-space vertical integral of the
// secant Chapman layer can be evaluated analytically: with t = sec(chi) e^-z
// the exponent becomes 0.5*(1 - ln(sec chi) + ln t - t) and the substitution
// turns the integral into a Gamma(1/2) times sqrt(2) factor, giving
//
//	TEC_full = Nm * H * sqrt(2*pi*e) * sqrt(cos chi).
//
// This is the honest version of the "Nm*H coefficient" shortcut the spec
// warns against: it is a real closed form, not a fudge factor, and it only
// matches the numerical integral when the integration ceiling contains the
// whole layer.  The profile report prints both values side by side.

// FullColumnTEC returns the analytic full-space vertical column density in
// m^-2 for a Chapman layer with peak density nm, scale height hScale and
// daytime zenith angle chiDeg.
func FullColumnTEC(nm, hScale, chiDeg float64) float64 {
	return nm * hScale * math.Sqrt(2*math.Pi*math.E) * math.Sqrt(math.Cos(chapman.DegToRad(chiDeg)))
}

// FullColumnTECU is FullColumnTEC expressed in TEC units.
func FullColumnTECU(nm, hScale, chiDeg float64) float64 {
	return chapman.MetersToTECU(FullColumnTEC(nm, hScale, chiDeg))
}

// ProfileFullColumnTECU is a convenience wrapper taking a profile.
func ProfileFullColumnTECU(p *chapman.Profile) float64 {
	return FullColumnTECU(p.Nm, p.HScale, p.ChiDeg)
}

// AnalyticCheck holds the comparison between a numerical integration result
// and the analytic full-space column.  A small Residual means the finite
// integration interval captured essentially the whole layer; a large one
// means the ceiling truncated the column.
type AnalyticCheck struct {
	FullPerM2   float64
	FullTECU    float64
	NumericTECU float64
	Residual    float64
}

// CheckAgainstAnalytic compares a converged TEC result against the closed
// form for the same layer.
func CheckAgainstAnalytic(p *chapman.Profile, r Result) AnalyticCheck {
	full := FullColumnTEC(p.Nm, p.HScale, p.ChiDeg)
	return AnalyticCheck{
		FullPerM2:   full,
		FullTECU:    chapman.MetersToTECU(full),
		NumericTECU: r.TecPerTECU,
		Residual:    chapman.RelativeError(r.TecPerM2, full),
	}
}
