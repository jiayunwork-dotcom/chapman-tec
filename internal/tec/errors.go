package tec

import (
	"errors"
	"fmt"
)

// Errors surfaced by the integrator.  All of them carry a message an
// operator can act on — a bad interval, a non-positive tolerance or an
// integral that refused to converge within the allowed refinement depth.

var (
	// ErrBadInterval is returned when the integration ceiling is not
	// above the ground.
	ErrBadInterval = errors.New("integration interval must have top above ground")

	// ErrBadTolerance is returned when the convergence tolerance is not a
	// positive number.
	ErrBadTolerance = errors.New("integration tolerance must be positive")

	// ErrBadDepth is returned when the refinement budget is not a
	// positive integer.
	ErrBadDepth = errors.New("refinement depth must be at least one")
)

// NotConvergedError reports that the step-size refinement exhausted its
// budget before the re-discretised integral changed by less than the
// requested tolerance.  The relative change and the tolerance are both part
// of the message so the failure is visible and diagnosable.
type NotConvergedError struct {
	LastChange float64
	Tolerance  float64
	Depth      int
}

// Error implements the error interface.
func (e *NotConvergedError) Error() string {
	return fmt.Sprintf(
		"TEC integral did not converge after %d refinements: last relative change %.3e still above tolerance %.3e",
		e.Depth, e.LastChange, e.Tolerance)
}
