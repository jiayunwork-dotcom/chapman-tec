package chapman

import (
	"fmt"
	"math"
)

const (
	TECUPerMetreSquared = 1e16

	MetresPerKilometre = 1e3

	DefaultGroundM = 0.0

	DefaultTopM = 1000.0 * MetresPerKilometre
)

func DegToRad(deg float64) float64 {
	return deg * (math.Pi / 180)
}

func RadToDeg(rad float64) float64 {
	return rad * (180 / math.Pi)
}

func KmToM(km float64) float64 {
	return km * MetresPerKilometre
}

func MToKm(m float64) float64 {
	return m / MetresPerKilometre
}

func TECUToMeters(tecU float64) float64 {
	return tecU * TECUPerMetreSquared
}

func MetersToTECU(perM2 float64) float64 {
	return perM2 / TECUPerMetreSquared
}

func DensityString(perM3 float64) string {
	return fmt.Sprintf("%.6e m^-3", perM3)
}

func AltitudeString(m float64) string {
	return fmt.Sprintf("%.1f km", MToKm(m))
}
