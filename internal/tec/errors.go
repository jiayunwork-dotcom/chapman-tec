package tec

import (
	"errors"
	"fmt"
)

var (
	ErrBadInterval = errors.New("integration interval must have top above ground")

	ErrBadTolerance = errors.New("integration tolerance must be positive")

	ErrBadDepth = errors.New("refinement depth must be at least one")
)

type NotConvergedError struct {
	LastChange float64
	Tolerance  float64
	Depth      int
}

func (e *NotConvergedError) Error() string {
	return fmt.Sprintf(
		"TEC integral did not converge after %d refinements: last relative change %.3e still above tolerance %.3e",
		e.Depth, e.LastChange, e.Tolerance)
}
