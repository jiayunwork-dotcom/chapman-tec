package tec

import (
	"fmt"
	"math"
)

type Integrand func(h float64) float64

func CompositeSimpson(f Integrand, a, b float64, n int) float64 {
	if n < 2 {
		n = 2
	}
	if n%2 != 0 {
		n++
	}
	h := (b - a) / float64(n)
	sum := f(a) + f(b)
	for i := 1; i < n; i++ {
		x := a + float64(i)*h
		if i%2 == 0 {
			sum += 2 * f(x)
		} else {
			sum += 4 * f(x)
		}
	}
	return sum * h / 3
}

type Refinement struct {
	Value       float64
	Segments    int
	Depth       int
	FinalChange float64
}

func RefineToConvergence(f Integrand, a, b, tol float64, minSegments, maxDepth int) (Refinement, error) {
	if a >= b {
		return Refinement{}, ErrBadInterval
	}
	if tol <= 0 || math.IsNaN(tol) {
		return Refinement{}, fmt.Errorf("%w: got %g", ErrBadTolerance, tol)
	}
	if maxDepth < 1 {
		return Refinement{}, fmt.Errorf("%w: got %d", ErrBadDepth, maxDepth)
	}
	if minSegments < 2 {
		minSegments = 2
	}
	if minSegments%2 != 0 {
		minSegments++
	}
	n := minSegments
	prev := CompositeSimpson(f, a, b, n)
	var lastChange float64
	for depth := 1; depth <= maxDepth; depth++ {
		n *= 2
		cur := CompositeSimpson(f, a, b, n)
		lastChange = relativeChange(cur, prev)
		if lastChange <= tol {
			return Refinement{Value: cur, Segments: n, Depth: depth, FinalChange: lastChange}, nil
		}
		prev = cur
	}
	return Refinement{Value: prev, Segments: n, Depth: maxDepth, FinalChange: lastChange},
		&NotConvergedError{LastChange: lastChange, Tolerance: tol, Depth: maxDepth}
}

func relativeChange(cur, prev float64) float64 {
	denom := math.Max(math.Abs(cur), 1e-30)
	return math.Abs(cur-prev) / denom
}
