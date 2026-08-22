package tec

import (
	"chapman-tec/internal/chapman"
)

// Coverage answers the question the cross-rule "raise hm" check depends on:
// does the fixed top altitude actually contain the whole layer, or is part
// of the electron column being cut off by the ceiling?  A TEC change caused
// by truncation is not a change in the physics — it must be visible.
type Coverage struct {
	// TopResidualRatio is Ne(top)/Nm, how strong the layer still is at
	// the ceiling.
	TopResidualRatio float64
	// ExtendedGainTECU is how much TEC would increase if the ceiling were
	// raised by three scale heights.
	ExtendedGainTECU float64
	// ExtendedGainRelative is the gain relative to the TEC inside the
	// original interval.
	ExtendedGainRelative float64
	// Sufficient is true when extending the ceiling barely changes the
	// integral, i.e. the fixed ceiling is high enough.
	Sufficient bool
}

// DefaultCoverageThreshold is the relative gain below which a ceiling is
// judged to contain the layer.  It is deliberately looser than the integral
// convergence tolerance: coverage is a physical judgement ("99% of the
// column is inside"), while the tolerance controls numerical accuracy.
const DefaultCoverageThreshold = 0.01

// EvaluateCoverage computes the fixed-ceiling diagnostics by integrating
// the profile over [ground, top] and again over [ground, top + 3H].  The
// extra band sits far above the peak where Ne is a decaying exponential, so
// a tiny gain means the original ceiling captured essentially the whole
// column.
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

// TopIsSufficient is a cheap decision helper used by the rules engine: the
// ceiling is adequate when extending it by three scale heights changes the
// TEC by less than the coverage threshold.
func TopIsSufficient(p *chapman.Profile, ground, top float64, opts Options) bool {
	cov, err := EvaluateCoverage(p, ground, top, opts)
	if err != nil {
		return false
	}
	return cov.Sufficient
}
