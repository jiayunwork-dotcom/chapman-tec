package model

import (
	"fmt"
	"io"

	"chapman-tec/internal/chapman"
	"chapman-tec/internal/tec"
)

// Report aggregates everything a single `profile` run needs to print: the
// scenario, the converged TEC integral, the peak-shape diagnostics and the
// ceiling coverage.  It is the value object handed to the CLI formatters.
type Report struct {
	Scenario Scenario
	TEC      tec.Result
	Diag     chapman.Diagnostics
	Coverage tec.Coverage
}

// Solve runs the complete pipeline for a scenario and bundles the results
// into a Report.  Every failure — bad parameters, peak below ground, a
// ceiling that does not contain the layer's interval, non-convergence — is
// returned as an error for the caller to render on stderr.
func Solve(s Scenario) (Report, error) {
	p, err := s.ToProfile()
	if err != nil {
		return Report{}, err
	}
	if err := p.ValidateAgainstGround(s.GroundM()); err != nil {
		return Report{}, err
	}
	if err := validateInterval(s); err != nil {
		return Report{}, err
	}
	if cached, ok := lookupSolve(s); ok {
		cached.Scenario = s
		return cached, nil
	}
	r, err := tec.ComputeTEC(p, s.GroundM(), s.TopM(), s.Options())
	if err != nil {
		return Report{}, err
	}
	d, err := p.Diagnostics(s.GroundM(), s.TopM(), peakIters)
	if err != nil {
		return Report{}, err
	}
	cov, err := tec.EvaluateCoverage(p, s.GroundM(), s.TopM(), s.Options())
	if err != nil {
		return Report{}, err
	}
	return Report{Scenario: s, TEC: r, Diag: d, Coverage: cov}, nil
}

// WriteReport prints the full profile report to w.
func WriteReport(w io.Writer, rep Report) error {
	_, err := io.WriteString(w, FormatProfileReport(rep.Scenario, rep.TEC, rep.Diag, rep.Coverage))
	return err
}

// SummaryLine returns a one-line digest for logs and the test suite.
func (rep Report) SummaryLine() string {
	return fmt.Sprintf("peak=%s Ne(peak)=%s TEC=%.3f TECU",
		chapman.AltitudeString(rep.Diag.PeakHeightM),
		chapman.DensityString(rep.Diag.PeakDensityPerM3),
		rep.TEC.TecPerTECU)
}
