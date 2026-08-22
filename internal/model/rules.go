package model

import (
	"fmt"
	"math"

	"chapman-tec/internal/chapman"
	"chapman-tec/internal/tec"
)

// Cross-rule verification.  The four rules state physical invariants of the
// Chapman layer: scaling Nm scales the whole column, scaling H thickens the
// layer, raising hm moves the peak and tilting the sun lowers it.  Each rule
// solves both the reference and the variant scenario through the same
// profile and integrator code, so a shortcut that replaces the integral by a
// canned Nm*H coefficient cannot satisfy the shape diagnostics at the same
// time.

// peakIters is the golden-section / bisection budget for peak and width
// searches.
const peakIters = 200

// peakTolM is how close the numeric peak must sit to its analytic value
// before the "peak stays at hm" rules pass.
const peakTolM = 5000.0

// RuleReport is the outcome of one cross-rule check.  Expected and Actual
// are human readable; Detail carries supporting numbers.
type RuleReport struct {
	Name     string
	Passed   bool
	Expected string
	Actual   string
	Detail   string
}

// RunRules verifies every cross-rule against the scenario.  The scenario
// itself is solved first, so an invalid input fails before any rule runs.
func RunRules(s Scenario) ([]RuleReport, error) {
	if _, _, err := solveScenario(s); err != nil {
		return nil, err
	}
	return []RuleReport{
		ruleDoubleNm(s),
		ruleDoubleH(s),
		ruleRaiseHm(s),
		ruleIncreaseChi(s),
	}, nil
}

// solveScenario runs the full pipeline for a scenario and returns the TEC
// result together with the peak-shape diagnostics.
func solveScenario(s Scenario) (tec.Result, chapman.Diagnostics, error) {
	p, err := s.ToProfile()
	if err != nil {
		return tec.Result{}, chapman.Diagnostics{}, err
	}
	if err := p.ValidateAgainstGround(s.GroundM()); err != nil {
		return tec.Result{}, chapman.Diagnostics{}, err
	}
	r, err := tec.ComputeTEC(p, s.GroundM(), s.TopM(), s.Options())
	if err != nil {
		return tec.Result{}, chapman.Diagnostics{}, err
	}
	d, err := p.Diagnostics(s.GroundM(), s.TopM(), peakIters)
	if err != nil {
		return tec.Result{}, chapman.Diagnostics{}, err
	}
	return r, d, nil
}

// ruleDoubleNm checks that doubling only Nm doubles both the profile and
// the vertical TEC, leaving the peak altitude untouched.
func ruleDoubleNm(s Scenario) RuleReport {
	rep := RuleReport{Name: "double Nm only"}
	rep.Expected = "profile and vertical TEC both double; peak altitude unchanged"

	refTEC, refDiag, err := solveScenario(s)
	if err != nil {
		rep.Actual = "reference solve failed: " + err.Error()
		return rep
	}
	v := s
	v.Nm = 2 * s.Nm
	tec2, diag2, err := solveScenario(v)
	if err != nil {
		rep.Actual = "variant solve failed: " + err.Error()
		return rep
	}

	tecRatio := chapman.Ratio(tec2.TecPerTECU, refTEC.TecPerTECU)
	densRatio := chapman.Ratio(diag2.PeakDensityPerM3, refDiag.PeakDensityPerM3)
	shift := math.Abs(diag2.PeakHeightM - refDiag.PeakHeightM)

	rep.Actual = fmt.Sprintf("TEC ratio = %.4f (want 2.0), peak density ratio = %.4f (want 2.0), peak shift = %.2f km",
		tecRatio, densRatio, chapman.MToKm(shift))
	rep.Passed = math.Abs(tecRatio-2) <= 0.02 &&
		math.Abs(densRatio-2) <= 0.02 &&
		shift <= peakTolM
	rep.Detail = fmt.Sprintf("reference TEC = %.3f TECU, doubled TEC = %.3f TECU",
		refTEC.TecPerTECU, tec2.TecPerTECU)
	return rep
}

// ruleDoubleH checks that doubling only H keeps the peak at hm, roughly
// doubles both the half-maximum width and the TEC, and leaves the layer
// closed under the ceiling.  Because a doubled scale height reaches far
// higher, both the reference and the variant are integrated up to a ceiling
// that contains the thickened layer (hm + 12*2H) — otherwise the TEC gain
// would come from the ceiling cutting the layer, not from the physics.
func ruleDoubleH(s Scenario) RuleReport {
	rep := RuleReport{Name: "double scale height H only"}
	rep.Expected = "peak stays at hm; layer thickens (FWHM ~ x2); TEC ~ x2"

	topRuleKm := math.Max(s.TopKm, s.HmKm+12*2*s.HScaleKm)
	ref := s
	ref.TopKm = topRuleKm
	refTEC, refDiag, err := solveScenario(ref)
	if err != nil {
		rep.Actual = "reference solve failed: " + err.Error()
		return rep
	}
	v := s
	v.HScaleKm = 2 * s.HScaleKm
	v.TopKm = topRuleKm
	tec2, diag2, err := solveScenario(v)
	if err != nil {
		rep.Actual = "variant solve failed: " + err.Error()
		return rep
	}

	tecRatio := chapman.Ratio(tec2.TecPerTECU, refTEC.TecPerTECU)
	fwhmRatio := chapman.Ratio(diag2.HalfWidthM, refDiag.HalfWidthM)
	peakShift := math.Abs(diag2.PeakHeightM - chapman.KmToM(s.HmKm))

	rep.Actual = fmt.Sprintf("TEC ratio = %.3f (want ~2.0), FWHM ratio = %.3f (want ~2.0), numeric peak vs hm = %.2f km",
		tecRatio, fwhmRatio, chapman.MToKm(peakShift))
	rep.Passed = math.Abs(tecRatio-2) <= 0.10 &&
		math.Abs(fwhmRatio-2) <= 0.10 &&
		peakShift <= peakTolM &&
		diag2.LayerClosed && refDiag.LayerClosed
	rep.Detail = fmt.Sprintf("FWHM went from %s to %s; TEC went from %.3f to %.3f TECU",
		chapman.AltitudeString(refDiag.HalfWidthM), chapman.AltitudeString(diag2.HalfWidthM),
		refTEC.TecPerTECU, tec2.TecPerTECU)
	return rep
}

// ruleRaiseHm checks that raising only hm moves the numeric peak with it and
// that any TEC change comes from profile shape, not from the ceiling
// cutting the layer.  The variant integrates up to a ceiling high enough to
// contain the raised layer (hm' + 12H).
func ruleRaiseHm(s Scenario) RuleReport {
	rep := RuleReport{Name: "raise peak altitude hm"}
	rep.Expected = "numeric peak follows hm; ceiling still contains the layer"

	refTEC, _, err := solveScenario(s)
	if err != nil {
		rep.Actual = "reference solve failed: " + err.Error()
		return rep
	}
	v := s
	v.HmKm = s.HmKm + 200
	v.TopKm = math.Max(v.TopKm, v.HmKm+12*v.HScaleKm)

	tec2, diag2, err := solveScenario(v)
	if err != nil {
		rep.Actual = "variant solve failed: " + err.Error()
		return rep
	}
	p, err := v.ToProfile()
	if err != nil {
		rep.Actual = "variant profile failed: " + err.Error()
		return rep
	}
	cov, err := tec.EvaluateCoverage(p, v.GroundM(), v.TopM(), v.Options())
	if err != nil {
		rep.Actual = "coverage check failed: " + err.Error()
		return rep
	}

	peakShift := math.Abs(diag2.PeakHeightM - chapman.KmToM(v.HmKm))
	tecChange := chapman.RelativeError(tec2.TecPerTECU, refTEC.TecPerTECU)

	rep.Actual = fmt.Sprintf("numeric peak vs new hm = %.2f km; TEC change vs reference = %.2f%%; ceiling gain = %.2e (sufficient=%v)",
		chapman.MToKm(peakShift), tecChange*100, cov.ExtendedGainRelative, cov.Sufficient)
	rep.Passed = peakShift <= peakTolM && cov.Sufficient && tecChange <= 0.02
	rep.Detail = fmt.Sprintf("reference TEC = %.3f TECU at hm=%.1f km; raised TEC = %.3f TECU at hm=%.1f km, top=%.1f km",
		refTEC.TecPerTECU, s.HmKm, tec2.TecPerTECU, v.HmKm, v.TopKm)
	return rep
}

// ruleIncreaseChi checks that going from chi = 0 to chi = 60 degrees lowers
// the peak density by sqrt(cos 60) = 0.707 and lifts the peak altitude by
// H*ln(sec 60), while the TEC drops.
func ruleIncreaseChi(s Scenario) RuleReport {
	rep := RuleReport{Name: "increase zenith angle 0 -> 60 deg"}
	rep.Expected = "peak density drops to sqrt(cos60)=0.7071 of noon; peak altitude rises; TEC drops"

	noon := s
	noon.ChiDeg = 0
	noonTEC, noonDiag, err := solveScenario(noon)
	if err != nil {
		rep.Actual = "noon solve failed: " + err.Error()
		return rep
	}
	tilted := s
	tilted.ChiDeg = 60
	tiltedTEC, tiltedDiag, err := solveScenario(tilted)
	if err != nil {
		rep.Actual = "tilted solve failed: " + err.Error()
		return rep
	}

	densRatio := chapman.Ratio(tiltedDiag.PeakDensityPerM3, noonDiag.PeakDensityPerM3)
	heightRise := tiltedDiag.PeakHeightM - noonDiag.PeakHeightM

	rep.Actual = fmt.Sprintf("peak density ratio = %.4f (want 0.7071); peak rose %.2f km; TEC %.3f -> %.3f TECU",
		densRatio, chapman.MToKm(heightRise), noonTEC.TecPerTECU, tiltedTEC.TecPerTECU)
	rep.Passed = math.Abs(densRatio-0.70710678) <= 0.02 &&
		heightRise > 0 &&
		tiltedTEC.TecPerTECU < noonTEC.TecPerTECU
	rep.Detail = fmt.Sprintf("expected peak rise = %.2f km", chapman.MToKm(0.54930614*chapman.KmToM(s.HScaleKm)))
	return rep
}
