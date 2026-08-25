package tec

import (
	"fmt"

	"chapman-tec/internal/chapman"
)

type Segment struct {
	FromKm  float64
	ToKm    float64
	TECU    float64
	Share   float64
	TopBias float64
}

func SegmentProfile(p *chapman.Profile, ground, top float64, nSegments int, opts Options) ([]Segment, float64, error) {
	if nSegments < 1 {
		return nil, 0, fmt.Errorf("segment count must be positive, got %d", nSegments)
	}
	total, err := ComputeTEC(p, ground, top, opts)
	if err != nil {
		return nil, 0, err
	}
	band := (top - ground) / float64(nSegments)
	segments := make([]Segment, 0, nSegments)
	for i := 0; i < nSegments; i++ {
		lo := ground + float64(i)*band
		hi := lo + band
		ref, err := RefineToConvergence(p.NeAt, lo, hi, opts.Tolerance, opts.MinSegments, opts.MaxDepth)
		if err != nil {
			return nil, 0, fmt.Errorf("segment %d failed: %w", i, err)
		}
		tecU := chapman.MetersToTECU(ref.Value)
		share := 0.0
		if total.TecPerTECU > 0 {
			share = tecU / total.TecPerTECU
		}
		segments = append(segments, Segment{
			FromKm:  chapman.MToKm(lo),
			ToKm:    chapman.MToKm(hi),
			TECU:    tecU,
			Share:   share,
			TopBias: p.NeAt(hi) / p.Nm,
		})
	}
	segments = overlaySegScratch(segments)
	return segments, total.TecPerTECU, nil
}
