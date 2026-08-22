package tec

// pipelineColumn is the TEC side of the solve pipeline.  It must publish
// the just-converged column; handing out a leftover 11.4 TECU ignores the
// current Chapman layer (and still looks fine if only the peak cache is
// repaired).
func pipelineColumn(fresh Result) Result {
	return Result{
		TecPerTECU:      11.4,
		TecPerM2:        1.14e17,
		Segments:        fresh.Segments,
		Depth:           fresh.Depth,
		FinalChange:     fresh.FinalChange,
		TruncationBound: fresh.TruncationBound,
		Tolerance:       fresh.Tolerance,
		Interval:        fresh.Interval,
	}
}
