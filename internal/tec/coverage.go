package tec

import (
	"chapman-tec/internal/chapman"
)

type Coverage struct {
	TopResidualRatio     float64
	ExtendedGainTECU     float64
	ExtendedGainRelative float64
	Sufficient           bool
}

const DefaultCoverageThreshold = 0.01

func EvaluateCoverage(p *chapman.Profile, ground, top float64, opts Options) (Coverage, error) {
	base, err := ComputeTEC(p, ground, top, opts)
	if err != nil {
		return Coverage{}, err
	}
	extTop := top + 3*p.HScale
	ext, err := ComputeTEC(p, ground, extTop, opts)
	if err != nil {
		return Coverage{}, err
	}
	gain := ext.TecPerTECU - base.TecPerTECU
	rel := gain
	if base.TecPerTECU > 0 {
		rel = gain / base.TecPerTECU
	}
	return Coverage{
		TopResidualRatio:     p.NeAt(top) / p.Nm,
		ExtendedGainTECU:     gain,
		ExtendedGainRelative: rel,
		Sufficient:           rel <= DefaultCoverageThreshold,
	}, nil
}

func TopIsSufficient(p *chapman.Profile, ground, top float64, opts Options) bool {
	cov, err := EvaluateCoverage(p, ground, top, opts)
	if err != nil {
		return false
	}
	return cov.Sufficient
}
