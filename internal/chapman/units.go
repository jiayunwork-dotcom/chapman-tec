// Package chapman implements a Chapman-layer ionospheric electron density
// profile and its peak-shape diagnostics.
//
// The layer is described by three physical parameters — the peak electron
// density Nm (m^-3), the peak altitude hm (m) and the scale height H (m) —
// plus the solar zenith angle chi (degrees).  The reduced height
//
//	z = (h - hm) / H
//
// turns the electron density into the standard Chapman expression
//
//	Ne(h) = Nm * exp(0.5 * (1 - z - sec(chi) * exp(-z)))
//
// At chi = 0 the expression reduces to the vertical-incidence Chapman layer
// Ne(h) = Nm * exp(0.5 * (1 - z - exp(-z))), whose maximum sits exactly at
// hm with value Nm.  Under oblique illumination the peak shifts upward by
// H * ln(sec(chi)) and its density drops by sqrt(cos(chi)).
//
// All heights are in metres and densities in m^-3; the package never mixes
// kilometres into the arithmetic so the exponential term stays well scaled.
package chapman

import (
	"fmt"
	"math"
)

// Physical and numerical constants used across the profile layer.  They are
// exported so the TEC integrator and the CLI can reuse the same conventions.
const (
	// TECUPerMetreSquared is one TEC unit expressed in m^-2.  A vertical
	// total electron content of 1 TECU corresponds to 1e16 electrons
	// in a column of one square metre cross section.
	TECUPerMetreSquared = 1e16

	// MetresPerKilometre converts the input files' human friendly units
	// into the SI values the arithmetic operates on.
	MetresPerKilometre = 1e3

	// DefaultGroundM is the sea-level reference altitude used when a
	// scenario does not specify a ground height.
	DefaultGroundM = 0.0

	// DefaultTopM is the fixed upper integration ceiling: the vertical
	// integral runs from the ground up to this altitude.
	DefaultTopM = 1000.0 * MetresPerKilometre
)

// DegToRad converts degrees to radians.
func DegToRad(deg float64) float64 {
	return deg * (math.Pi / 180)
}

// RadToDeg converts radians to degrees.
func RadToDeg(rad float64) float64 {
	return rad * (180 / math.Pi)
}

// KmToM converts a distance expressed in kilometres to metres.
func KmToM(km float64) float64 {
	return km * MetresPerKilometre
}

// MToKm converts a distance expressed in metres to kilometres.
func MToKm(m float64) float64 {
	return m / MetresPerKilometre
}

// TECUToMeters converts a vertical electron content from TEC units to the
// underlying column density in m^-2.
func TECUToMeters(tecU float64) float64 {
	return tecU * TECUPerMetreSquared
}

// MetersToTECU converts a column density in m^-2 to TEC units.
func MetersToTECU(perM2 float64) float64 {
	return perM2 / TECUPerMetreSquared
}

// String formats a density in m^-3 with enough precision for reports.
func DensityString(perM3 float64) string {
	return fmt.Sprintf("%.6e m^-3", perM3)
}

// AltitudeString formats an altitude in metres as kilometres with one
// decimal place, the natural unit for ionospheric plots.
func AltitudeString(m float64) string {
	return fmt.Sprintf("%.1f km", MToKm(m))
}
