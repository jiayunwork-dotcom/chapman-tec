package chapman

import (
	"math"
	"strconv"
)

const (
	MinZenithDeg = 0.0

	MaxDayZenithDeg = 90.0
)

func IsDaySide(chiDeg float64) bool {
	return chiDeg >= MinZenithDeg && chiDeg < MaxDayZenithDeg
}

func SecantOf(chiDeg float64) float64 {
	cos := math.Cos(DegToRad(chiDeg))
	if cos <= 0 {
		return math.Inf(1)
	}
	return 1 / cos
}

func SolarElevation(chiDeg float64) float64 {
	return MaxDayZenithDeg - chiDeg
}

func PeakOffsetHeight(hScale, chiDeg float64) float64 {
	if !IsDaySide(chiDeg) {
		return math.Inf(1)
	}
	return hScale * math.Log(SecantOf(chiDeg))
}

func PeakDensityFactor(chiDeg float64) float64 {
	if !IsDaySide(chiDeg) {
		return 0
	}
	return math.Sqrt(math.Cos(DegToRad(chiDeg)))
}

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

type AngleError struct {
	Kind    string
	Angle   float64
	Message string
}

func (e *AngleError) Error() string {
	return e.Message + " (got " + formatDegrees(e.Angle) + ")"
}

func formatDegrees(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64) + " deg"
}
