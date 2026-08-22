package chapman

import (
	"math"
	"strconv"
)

// Solar zenith angle handling.  The Chapman expression contains the secant
// of the zenith angle, so the physically meaningful daytime range is
// [0, 90) degrees: at 90 degrees the secant diverges and beyond 90 degrees
// the sun is below the horizon, where no daytime Chapman layer exists.
// The CLI and the integrator reject out-of-range angles with an explicit
// error instead of silently producing a negative or vanishing profile.
const (
	// MinZenithDeg is the smallest valid zenith angle (sun at the zenith).
	MinZenithDeg = 0.0

	// MaxDayZenithDeg is the largest angle at which a daytime Chapman
	// layer may be evaluated.  The bound is exclusive.
	MaxDayZenithDeg = 90.0
)

// IsDaySide reports whether chi lies inside the daytime range
// [0, 90) degrees.  Night-side angles (>= 90) and negative angles are
// rejected by the parameter validation.
func IsDaySide(chiDeg float64) bool {
	return chiDeg >= MinZenithDeg && chiDeg < MaxDayZenithDeg
}

// SecantOf returns 1/cos(chi) for a daytime zenith angle.  For angles at or
// beyond the terminator the cosine is non-positive and the secant is not a
// finite number; callers that bypass validation must check IsDaySide first.
func SecantOf(chiDeg float64) float64 {
	cos := math.Cos(DegToRad(chiDeg))
	if cos <= 0 {
		return math.Inf(1)
	}
	return 1 / cos
}

// SolarElevation returns the complement of the zenith angle, i.e. the sun's
// elevation above the horizon in degrees.
func SolarElevation(chiDeg float64) float64 {
	return MaxDayZenithDeg - chiDeg
}

// PeakOffsetHeight returns H * ln(sec(chi)), the upward displacement of the
// layer maximum caused by oblique illumination.  At chi = 0 the shift is
// zero and the maximum stays at hm.
func PeakOffsetHeight(hScale, chiDeg float64) float64 {
	if !IsDaySide(chiDeg) {
		return math.Inf(1)
	}
	return hScale * math.Log(SecantOf(chiDeg))
}

// PeakDensityFactor returns sqrt(cos(chi)), the factor by which oblique
// illumination lowers the peak density relative to noon (chi = 0).  At
// chi = 60 degrees the factor is sqrt(0.5) ~ 0.7071.
func PeakDensityFactor(chiDeg float64) float64 {
	if !IsDaySide(chiDeg) {
		return 0
	}
	return math.Sqrt(math.Cos(DegToRad(chiDeg)))
}

// ZenithAngleError builds the error message attached to an out-of-range
// zenith angle.  It distinguishes the night-side case (>= 90 degrees) from
// the physically impossible negative case.
func ZenithAngleError(chiDeg float64) error {
	if chiDeg >= MaxDayZenithDeg {
		return &AngleError{
			Kind:    "night-side",
			Angle:   chiDeg,
			Message: "solar zenith angle >= 90 deg is night-side; no daytime Chapman layer",
		}
	}
	return &AngleError{
		Kind:    "negative",
		Angle:   chiDeg,
		Message: "solar zenith angle must be within [0, 90) deg",
	}
}

// AngleError carries a structured description of an invalid zenith angle so
// the CLI can print a precise message while tests can assert the category.
type AngleError struct {
	Kind    string
	Angle   float64
	Message string
}

// Error implements the error interface.
func (e *AngleError) Error() string {
	return e.Message + " (got " + formatDegrees(e.Angle) + ")"
}

func formatDegrees(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64) + " deg"
}
