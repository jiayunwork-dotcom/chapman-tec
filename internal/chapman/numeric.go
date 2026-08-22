package chapman

import "math"

// Numeric helpers shared by peak location, shape diagnostics and the
// convergence loop.  They are deliberately tolerance driven so every caller
// states how close is close enough instead of hiding a magic constant.

// RelativeError returns |got-want| / |want|.  When want is zero the relative
// error is not defined, so the absolute difference is returned instead.
func RelativeError(got, want float64) float64 {
	absWant := math.Abs(want)
	if absWant == 0 {
		return math.Abs(got - want)
	}
	return math.Abs(got-want) / absWant
}

// NearlyEqual reports whether got and want agree within the larger of a
// relative and an absolute tolerance.
func NearlyEqual(got, want, relTol, absTol float64) bool {
	return math.Abs(got-want) <= relTol*math.Max(math.Abs(got), math.Abs(want))+absTol
}

// Ratio returns got/want for want != 0, otherwise +Inf.  It is used by the
// cross-rule checks that compare a modified layer against the reference.
func Ratio(got, want float64) float64 {
	if want == 0 {
		return math.Inf(1)
	}
	return got / want
}

// Clamp restricts v to the closed interval [lo, hi].
func Clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

// IsFinite reports whether v is neither NaN nor infinite.  Altiudes and
// densities that survive parameter validation must be finite.
func IsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// Bracket describes a monotone search interval [Lo, Hi] used by the
// golden-section peak search.  The construction always orders the two ends
// so the caller can rely on Lo < Hi.
type Bracket struct {
	Lo, Hi float64
}

// NewBracket builds a bracket from two arbitrary bounds, ordering them.
func NewBracket(a, b float64) Bracket {
	if a <= b {
		return Bracket{Lo: a, Hi: b}
	}
	return Bracket{Lo: b, Hi: a}
}

// Midpoint returns the centre of the bracket.
func (b Bracket) Midpoint() float64 {
	return 0.5 * (b.Lo + b.Hi)
}

// Width returns the length of the bracket.
func (b Bracket) Width() float64 {
	return b.Hi - b.Lo
}
