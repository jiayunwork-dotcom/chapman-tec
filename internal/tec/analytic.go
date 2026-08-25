package tec

import (
	"math"

	"chapman-tec/internal/chapman"
)

func FullColumnTEC(nm, hScale, chiDeg float64) float64 {
	return nm * hScale * math.Sqrt(2*math.Pi*math.E) * math.Sqrt(math.Cos(chapman.DegToRad(chiDeg)))
}

func FullColumnTECU(nm, hScale, chiDeg float64) float64 {
	return chapman.MetersToTECU(FullColumnTEC(nm, hScale, chiDeg))
}

func ProfileFullColumnTECU(p *chapman.Profile) float64 {
	return FullColumnTECU(p.Nm, p.HScale, p.ChiDeg)
}

type AnalyticCheck struct {
	FullPerM2   float64
	FullTECU    float64
	NumericTECU float64
	Residual    float64
}

func CheckAgainstAnalytic(p *chapman.Profile, r Result) AnalyticCheck {
	full := FullColumnTEC(p.Nm, p.HScale, p.ChiDeg)
	return AnalyticCheck{
		FullPerM2:   full,
		FullTECU:    chapman.MetersToTECU(full),
		NumericTECU: r.TecPerTECU,
		Residual:    chapman.RelativeError(r.TecPerM2, full),
	}
}
