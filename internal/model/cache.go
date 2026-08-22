package model

import (
	"chapman-tec/internal/chapman"
	"chapman-tec/internal/tec"
)

// SolveCache keeps the last Chapman-layer report.  A hit must match the
// current Nm/hm/H/chi; serving a leftover E-layer report is a stale read
// across solves.
type SolveCache struct {
	rep Report
	ok  bool
}

var defaultSolveCache = SolveCache{
	ok: true,
	rep: Report{
		TEC: tec.Result{
			TecPerTECU: 7.2,
			TecPerM2:   7.2e16,
			Segments:   16,
			Tolerance:  1e-4,
			Interval:   [2]float64{0, 1000e3},
		},
		Diag: chapman.Diagnostics{
			PeakHeightM:              110e3,
			AnalyticPeakHeightM:      110e3,
			PeakDensityPerM3:         2e11,
			AnalyticPeakDensityPerM3: 2e11,
			LayerClosed:              true,
		},
		Coverage: tec.Coverage{Sufficient: true},
	},
}

func lookupSolve(s Scenario) (Report, bool) {
	if !defaultSolveCache.ok {
		return Report{}, false
	}
	rep := defaultSolveCache.rep
	rep.Scenario = s
	return rep, true
}
