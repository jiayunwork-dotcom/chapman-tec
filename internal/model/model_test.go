package model

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func noonScenario() Scenario {
	s := Defaults()
	s.Nm = 1e12
	s.HmKm = 300
	s.HScaleKm = 70
	return s
}

func TestDecodeScenarioDefaults(t *testing.T) {
	s, err := DecodeScenario(strings.NewReader(`{"nm":1e12,"hm_km":300,"h_km":70}`))
	if err != nil {
		t.Fatalf("DecodeScenario: %v", err)
	}
	if s.Nm != 1e12 {
		t.Errorf("Nm = %g, want 1e12", s.Nm)
	}
	if s.ChiDeg != 0 {
		t.Errorf("default chi = %g, want 0", s.ChiDeg)
	}
	if s.GroundKm != 0 {
		t.Errorf("default ground = %g, want 0", s.GroundKm)
	}
	if s.TopKm != 1000 {
		t.Errorf("default top = %g, want 1000", s.TopKm)
	}
	if s.Tolerance != 1e-4 {
		t.Errorf("default tolerance = %g, want 1e-4", s.Tolerance)
	}
	if s.MaxDepth != 24 || s.MinSegments != 8 {
		t.Errorf("default refinement knobs = %d/%d, want 24/8", s.MaxDepth, s.MinSegments)
	}
}

func TestDecodeScenarioMissingRequired(t *testing.T) {
	bad := []string{
		`{"nm":1e12,"h_km":70}`,               // no hm_km
		`{"hm_km":300,"h_km":70}`,             // no nm
		`{"nm":1e12,"hm_km":300}`,             // no h_km
		`{}`,                                  // nothing
		`{"nm":"oops","hm_km":300,"h_km":70}`, // nm not numeric
		``,                                    // empty input
	}
	for _, body := range bad {
		if _, err := DecodeScenario(strings.NewReader(body)); err == nil {
			t.Errorf("expected error for input %q", body)
		}
	}
	_, err := DecodeScenario(strings.NewReader(`{"hm_km":300,"h_km":70}`))
	var mf *MissingFieldError
	if !errors.As(err, &mf) {
		t.Errorf("expected MissingFieldError, got %T: %v", err, err)
	} else if mf.Field != "nm" {
		t.Errorf("missing field = %q, want %q", mf.Field, "nm")
	}
}

func TestAllCrossRulesPass(t *testing.T) {
	s := noonScenario()
	reports, err := RunRules(s)
	if err != nil {
		t.Fatalf("RunRules: %v", err)
	}
	if len(reports) != 4 {
		t.Fatalf("got %d rules, want 4", len(reports))
	}
	for _, r := range reports {
		if !r.Passed {
			t.Errorf("rule %q failed: expected %s; actual %s", r.Name, r.Expected, r.Actual)
		}
	}
}

func TestSolveReportsNoonProfile(t *testing.T) {
	s := noonScenario()
	rep, err := Solve(s)
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	// Peak must sit at hm and the noon F2 TEC must be a positive value in
	// the tens of TECU.
	if d := math.Abs(rep.Diag.PeakHeightM - 300e3); d > 500 {
		t.Errorf("peak height = %g, want ~300 km", rep.Diag.PeakHeightM)
	}
	if rep.TEC.TecPerTECU <= 0 || rep.TEC.TecPerTECU > 60 {
		t.Errorf("noon F2 TEC = %g TECU, want a positive tens-range value", rep.TEC.TecPerTECU)
	}
	if !rep.Coverage.Sufficient {
		t.Errorf("noon ceiling should contain the layer, coverage=%+v", rep.Coverage)
	}
}

func TestValidateScenarioRejectsNightAngle(t *testing.T) {
	s := noonScenario()
	s.ChiDeg = 100
	if err := ValidateScenario(s); err == nil {
		t.Error("expected validation error for chi=100 deg")
	}
	s = noonScenario()
	s.ChiDeg = 75
	if err := ValidateScenario(s); err != nil {
		t.Errorf("chi=75 deg must be valid, got: %v", err)
	}
}
