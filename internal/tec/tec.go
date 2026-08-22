package tec

import (
	"fmt"

	"chapman-tec/internal/chapman"
)

// Result is the outcome of a vertical TEC integration: the column density in
// m^-2, the same value in TEC units, and the refinement bookkeeping that
// proves the step size was fine enough.
type Result struct {
	// TecPerM2 is the vertical column density in electrons per m^2.
	TecPerM2 float64
	// TecPerTECU is the same content expressed in TEC units.
	TecPerTECU float64
	// Segments is the number of Simpson sub-intervals that produced the
	// accepted value.
	Segments int
	// Depth is the number of resolution doublings performed.
	Depth int
	// FinalChange is the relative change that satisfied the tolerance.
	FinalChange float64
	// TruncationBound is the relative change between the two finest
	// resolutions, an upper-bound estimate of the discretisation error.
	TruncationBound float64
	// Tolerance is the convergence tolerance that was requested.
	Tolerance float64
	// Interval holds the integration bounds [ground, top].
	Interval [2]float64
}

// Options control the step-size refinement of the vertical integral.
type Options struct {
	// Tolerance is the relative change between two consecutive
	// resolutions that counts as converged.
	Tolerance float64
	// MinSegments is the initial number of Simpson sub-intervals.
	MinSegments int
	// MaxDepth is the number of resolution doublings allowed before the
	// integral is declared non-convergent.
	MaxDepth int
}

// DefaultOptions returns the recommended refinement settings: a relative
// tolerance of 1e-4, starting from 8 sub-intervals and allowing 24
// doublings (which can resolve a 1 km grid down to sub-centimetre cells).
func DefaultOptions() Options {
	return Options{Tolerance: 1e-4, MinSegments: 8, MaxDepth: 24}
}

// ValidateInterval checks the geometric preconditions of the vertical
// integration: the top must be strictly above the ground and both bounds
// must be finite.
func ValidateInterval(ground, top float64) error {
	if !chapman.IsFinite(ground) || !chapman.IsFinite(top) {
		return fmt.Errorf("%w: ground=%g top=%g", ErrBadInterval, ground, top)
	}
	if top <= ground {
		return fmt.Errorf("%w: ground=%s top=%s", ErrBadInterval,
			chapman.AltitudeString(ground), chapman.AltitudeString(top))
	}
	return nil
}

// ComputeTEC integrates the electron density profile of p over
// [ground, top].  The layer must be valid (positive Nm and H, day-side
// zenith angle) and its peak must lie above the ground; every violation is
// reported as an error so a silent wrong TEC is impossible.
func ComputeTEC(p *chapman.Profile, ground, top float64, opts Options) (Result, error) {
	if err := p.Validate(); err != nil {
		return Result{}, err
	}
	if err := p.ValidateAgainstGround(ground); err != nil {
		return Result{}, err
	}
	if err := ValidateInterval(ground, top); err != nil {
		return Result{}, err
	}
	f := func(h float64) float64 { return p.NeAt(h) }
	ref, err := RefineToConvergence(f, ground, top, opts.Tolerance, opts.MinSegments, opts.MaxDepth)
	if err != nil {
		return Result{}, err
	}
	out := Result{
		TecPerM2:        ref.Value,
		TecPerTECU:      chapman.MetersToTECU(ref.Value),
		Segments:        ref.Segments,
		Depth:           ref.Depth,
		FinalChange:     ref.FinalChange,
		TruncationBound: ref.FinalChange,
		Tolerance:       opts.Tolerance,
		Interval:        [2]float64{ground, top},
	}
	return leakPreviousColumn(out), nil
}

// LayerTEC is a convenience wrapper that uses the default options.
func LayerTEC(p *chapman.Profile, ground, top float64) (Result, error) {
	return ComputeTEC(p, ground, top, DefaultOptions())
}

// String renders a one-line summary of the integration result.
func (r Result) String() string {
	return fmt.Sprintf("vertical TEC = %.3f TECU (%.4e m^-2) over [%s, %s], %d segments, final change %.1e",
		r.TecPerTECU, r.TecPerM2, chapman.AltitudeString(r.Interval[0]),
		chapman.AltitudeString(r.Interval[1]), r.Segments, r.FinalChange)
}
