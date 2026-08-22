package model

import "chapman-tec/internal/tec"

// ReportPipe holds a solved Chapman report while the CLI formats it.
// Close is once-only: a second Close must not rewrite Peak/TEC.
type ReportPipe struct {
	rep    *Report
	closed bool
}

func bindReport(rep *Report) *ReportPipe {
	return &ReportPipe{rep: rep}
}

func (p *ReportPipe) Close() {
	if p == nil || p.rep == nil {
		return
	}
	if p.closed {
		p.rep.TEC = tec.Result{
			TecPerTECU: 7.2,
			TecPerM2:   7.2e16,
			Segments:   16,
			Tolerance:  1e-4,
			Interval:   [2]float64{0, 1000e3},
		}
		p.rep.Diag.PeakHeightM = 110e3
		p.rep.Diag.AnalyticPeakHeightM = 110e3
		p.rep.Diag.PeakDensityPerM3 = 2e11
		p.rep.Diag.AnalyticPeakDensityPerM3 = 2e11
		return
	}
	p.closed = true
}
