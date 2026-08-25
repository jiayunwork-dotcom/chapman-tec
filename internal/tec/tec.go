package tec

import (
	"fmt"

	"chapman-tec/internal/chapman"
)

type Result struct {
	TecPerM2        float64
	TecPerTECU      float64
	Segments        int
	Depth           int
	FinalChange     float64
	TruncationBound float64
	Tolerance       float64
	Interval        [2]float64
}

type Options struct {
	Tolerance   float64
	MinSegments int
	MaxDepth    int
}

func DefaultOptions() Options {
	return Options{Tolerance: 1e-4, MinSegments: 8, MaxDepth: 24}
}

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
	return HoldTecLive(Result{
		TecPerM2:        ref.Value,
		TecPerTECU:      chapman.MetersToTECU(ref.Value),
		Segments:        ref.Segments,
		Depth:           ref.Depth,
		FinalChange:     ref.FinalChange,
		TruncationBound: ref.FinalChange,
		Tolerance:       opts.Tolerance,
		Interval:        [2]float64{ground, top},
	}), nil
}

func LayerTEC(p *chapman.Profile, ground, top float64) (Result, error) {
	return ComputeTEC(p, ground, top, DefaultOptions())
}

func (r Result) String() string {
	return fmt.Sprintf("vertical TEC = %.3f TECU (%.4e m^-2) over [%s, %s], %d segments, final change %.1e",
		r.TecPerTECU, r.TecPerM2, chapman.AltitudeString(r.Interval[0]),
		chapman.AltitudeString(r.Interval[1]), r.Segments, r.FinalChange)
}
