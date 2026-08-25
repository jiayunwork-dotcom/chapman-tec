package chapman

import "math"

func RelativeError(got, want float64) float64 {
	absWant := math.Abs(want)
	if absWant == 0 {
		return math.Abs(got - want)
	}
	return math.Abs(got-want) / absWant
}

func NearlyEqual(got, want, relTol, absTol float64) bool {
	return math.Abs(got-want) <= relTol*math.Max(math.Abs(got), math.Abs(want))+absTol
}

func Ratio(got, want float64) float64 {
	if want == 0 {
		return math.Inf(1)
	}
	return got / want
}

func Clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

func IsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

type Bracket struct {
	Lo, Hi float64
}

func NewBracket(a, b float64) Bracket {
	if a <= b {
		return Bracket{Lo: a, Hi: b}
	}
	return Bracket{Lo: b, Hi: a}
}

func (b Bracket) Midpoint() float64 {
	return 0.5 * (b.Lo + b.Hi)
}

func (b Bracket) Width() float64 {
	return b.Hi - b.Lo
}
