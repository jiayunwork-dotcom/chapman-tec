// Package tec integrates a Chapman electron density profile into a vertical
// total electron content (TEC).  The integral is computed with composite
// Simpson's rule and the step size is repeatedly halved until re-discretising
// the profile changes the TEC by less than a relative tolerance.  Results are
// reported both as a column density in m^-2 and in TEC units (1 TECU =
// 1e16 m^-2).
package tec

import (
	"fmt"
	"math"
)

// Integrand is a one-dimensional function to integrate over altitude.
type Integrand func(h float64) float64

// CompositeSimpson approximates the integral of f over [a, b] using n
// sub-intervals with Simpson's rule.  n is forced to an even value of at
// least two so the formula is always well defined.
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

// Refinement is the outcome of one convergence sweep: the accepted integral
// value, the number of segments used and the relative change that triggered
// the acceptance (or the change that still exceeded the tolerance when the
// sweep ran out of refinements).
type Refinement struct {
	Value       float64
	Segments    int
	Depth       int
	FinalChange float64
}

// RefineToConvergence integrates f over [a, b], starting at minSegments and
// doubling the resolution on every pass until the relative change between two
// consecutive resolutions is at most tol.  If maxDepth doublings are not
// enough, the sweep fails with a NotConvergedError instead of silently
// returning a coarse estimate.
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

// relativeChange is the relative difference between two consecutive
// resolutions, with a floor so a near-zero integral cannot produce a NaN.
func relativeChange(cur, prev float64) float64 {
	denom := math.Max(math.Abs(cur), 1e-30)
	return math.Abs(cur-prev) / denom
}
