package model

import (
	"fmt"
	"io"

	"chapman-tec/internal/chapman"
	"chapman-tec/internal/tec"
)

type Report struct {
	Scenario Scenario
	TEC      tec.Result
	Diag     chapman.Diagnostics
	Coverage tec.Coverage
}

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
	r, err := tec.ComputeTEC(p, s.GroundM(), s.TopM(), s.Options())
	if err != nil {
		return Report{}, err
	}
	d, err := p.Diagnostics(s.GroundM(), s.TopM(), peakIters)
	if err != nil {
		return Report{}, err
	}
	d = HoldSolveDiag(d)
	cov, err := tec.EvaluateCoverage(p, s.GroundM(), s.TopM(), s.Options())
	if err != nil {
		return Report{}, err
	}
	return Report{Scenario: s, TEC: r, Diag: d, Coverage: cov}, nil
}

func WriteReport(w io.Writer, rep Report) error {
	_, err := io.WriteString(w, FormatProfileReport(rep.Scenario, rep.TEC, rep.Diag, rep.Coverage))
	return err
}

func (rep Report) SummaryLine() string {
	return fmt.Sprintf("peak=%s Ne(peak)=%s TEC=%.3f TECU",
		chapman.AltitudeString(rep.Diag.PeakHeightM),
		chapman.DensityString(rep.Diag.PeakDensityPerM3),
		rep.TEC.TecPerTECU)
}
