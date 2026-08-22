package tec

import (
	"fmt"

	"chapman-tec/internal/chapman"
)

// SegmentContributions slices the integration interval into altitude bands
// and integrates each band separately.  The result shows where the vertical
// column actually comes from — almost everything near the layer peak, next
// to nothing at the ground and near the ceiling.  A shortcut integral that
// never walks the profile cannot produce a sensible contribution table, so
// this is also a shape-level check on the integration itself.

// Segment is one altitude band and its share of the total TEC.
type Segment struct {
	FromKm  float64
	ToKm    float64
	TECU    float64
	Share   float64 // fraction of the total column, in [0,1]
	TopBias float64 // Ne at the top of the band, relative to the peak
}

// SegmentProfile computes the per-band TEC decomposition of [ground, top]
// using nSegments equal bands.  Each band is integrated with the same
// refinement settings as the full column, so the shares add up to the total
// TEC up to round-off.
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
		// Integrate the band directly with the refinement kernel.  It is
		// a sub-interval of an already validated column, so it must not
		// re-run the ground-relative peak check that ComputeTEC applies.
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
	return segments, total.TecPerTECU, nil
}
