package model

import (
	"fmt"
	"io"
	"strings"

	"chapman-tec/internal/chapman"
	"chapman-tec/internal/tec"
)

// Text rendering for the CLI.  Every number printed here comes from an
// actual solve — the peak from the analytic and golden-section maxima, the
// TEC from the converged integral — never from a canned estimate.

// FormatProfileReport renders the full solve report: layer parameters,
// peak location, vertical TEC and shape diagnostics.
func FormatProfileReport(s Scenario, r tec.Result, d chapman.Diagnostics, cov tec.Coverage) string {
	var b strings.Builder
	fmt.Fprintf(&b, "== Chapman layer ==\n")
	fmt.Fprintf(&b, "  Nm    = %s\n", chapman.DensityString(s.Nm))
	fmt.Fprintf(&b, "  hm    = %s\n", chapman.AltitudeString(chapman.KmToM(s.HmKm)))
	fmt.Fprintf(&b, "  H     = %s\n", chapman.AltitudeString(chapman.KmToM(s.HScaleKm)))
	fmt.Fprintf(&b, "  chi   = %.1f deg\n", s.ChiDeg)
	fmt.Fprintf(&b, "  range = [%s, %s]\n\n",
		chapman.AltitudeString(chapman.KmToM(s.GroundKm)),
		chapman.AltitudeString(chapman.KmToM(s.TopKm)))

	fmt.Fprintf(&b, "== Peak ==\n")
	fmt.Fprintf(&b, "  analytic peak at %s, Ne = %s\n",
		chapman.AltitudeString(d.AnalyticPeakHeightM), chapman.DensityString(d.AnalyticPeakDensityPerM3))
	fmt.Fprintf(&b, "  numeric  peak at %s, Ne = %s\n",
		chapman.AltitudeString(d.PeakHeightM), chapman.DensityString(d.PeakDensityPerM3))
	fmt.Fprintf(&b, "  numeric-analytic offset = %.3f km\n\n", chapman.MToKm(d.PeakOffsetM))

	fmt.Fprintf(&b, "== Vertical TEC ==\n")
	fmt.Fprintf(&b, "  TEC = %.3f TECU (%.4e m^-2)\n", r.TecPerTECU, r.TecPerM2)
	fmt.Fprintf(&b, "  converged after %d doublings, %d segments, final relative change %.2e\n\n",
		r.Depth, r.Segments, r.FinalChange)

	// Closed-form reference for the same layer: if the numeric integral
	// drifts from it, the fixed ceiling is truncating the column.
	if p, err := s.ToProfile(); err == nil {
		full := tec.ProfileFullColumnTECU(p)
		residual := chapman.RelativeError(r.TecPerM2, tec.FullColumnTEC(p.Nm, p.HScale, p.ChiDeg))
		fmt.Fprintf(&b, "  full-space analytic reference = %.3f TECU (numeric vs closed form: %.2e)\n\n",
			full, residual)
	}

	fmt.Fprintf(&b, "== Shape diagnostics ==\n")
	closed := "closed"
	if !d.LayerClosed {
		closed = "truncated by ceiling"
	}
	fmt.Fprintf(&b, "  half-width (FWHM) = %s, 10%% width = %s, layer %s\n",
		chapman.AltitudeString(d.HalfWidthM), chapman.AltitudeString(d.OneTenthWidthM), closed)
	fmt.Fprintf(&b, "  centroid = %s, sigma = %s\n",
		chapman.AltitudeString(d.CentroidHeightM), chapman.AltitudeString(d.StdDevM))
	fmt.Fprintf(&b, "  Ne(top)/Nm = %.2e\n", d.NeTopRatio)
	fmt.Fprintf(&b, "  coverage: top %s the layer (extending +3H adds %.3f TECU)\n",
		coverageWord(cov), cov.ExtendedGainTECU)
	return b.String()
}

func coverageWord(cov tec.Coverage) string {
	if cov.Sufficient {
		return "contains"
	}
	return "does not fully contain"
}

// FormatSampleTable renders the discretised Ne(h) profile as a table.  When
// normalize is true the last column is Ne/Nm instead of the absolute density,
// which shows the layer shape directly.
func FormatSampleTable(ground, top float64, n int, p *chapman.Profile, normalize bool) (string, error) {
	samples, err := p.Scan(ground, top, n)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	if normalize {
		fmt.Fprintf(&b, "%-10s %-10s %s\n", "h (km)", "z", "Ne/Nm")
	} else {
		fmt.Fprintf(&b, "%-10s %-10s %s\n", "h (km)", "z", "Ne (m^-3)")
	}
	for _, s := range samples {
		if normalize {
			fmt.Fprintf(&b, "%-10.1f %-10.3f %-12.6f\n", chapman.MToKm(s.HeightM), s.ReducedHeight, s.ElectronDensity/p.Nm)
		} else {
			fmt.Fprintf(&b, "%-10.1f %-10.3f %s\n", chapman.MToKm(s.HeightM), s.ReducedHeight, chapman.DensityString(s.ElectronDensity))
		}
	}
	return b.String(), nil
}

// WriteRules renders the cross-rule verification report to w.
func WriteRules(w io.Writer, reports []RuleReport) {
	for _, r := range reports {
		mark := "PASS"
		if !r.Passed {
			mark = "FAIL"
		}
		fmt.Fprintf(w, "[%s] %s\n", mark, r.Name)
		fmt.Fprintf(w, "      expected: %s\n", r.Expected)
		fmt.Fprintf(w, "      actual:   %s\n", r.Actual)
		if r.Detail != "" {
			fmt.Fprintf(w, "      detail:   %s\n", r.Detail)
		}
	}
}
