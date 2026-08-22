// Package model bridges the JSON scenario files, the Chapman profile and the
// TEC integrator.  It owns the input defaults, the required-field checks and
// the cross-rule verification that proves doubling Nm doubles the column,
// doubling H thickens the layer, and so on.
package model

import (
	"fmt"

	"chapman-tec/internal/chapman"
	"chapman-tec/internal/tec"
)

// Scenario is the decoded content of an input JSON file.  Heights are kept
// in kilometres (the unit users type), densities in m^-3 and the zenith
// angle in degrees.  The zero value of a field never means "use the
// default": the decoder decides defaults by whether the JSON key exists, so
// an explicit Nm = 0 is forwarded to the validator and rejected there.
type Scenario struct {
	Nm          float64 `json:"nm"`
	HmKm        float64 `json:"hm_km"`
	HScaleKm    float64 `json:"h_km"`
	ChiDeg      float64 `json:"chi_deg"`
	GroundKm    float64 `json:"ground_km"`
	TopKm       float64 `json:"top_km"`
	Tolerance   float64 `json:"tolerance"`
	MaxDepth    int     `json:"max_depth"`
	MinSegments int     `json:"min_segments"`
}

// Defaults returns a scenario holding only the well-known defaults; the
// required fields (nm, hm_km, h_km) stay at their zero value and must be
// supplied by the input file.
func Defaults() Scenario {
	return Scenario{
		ChiDeg:      0,
		GroundKm:    0,
		TopKm:       1000,
		Tolerance:   1e-4,
		MaxDepth:    24,
		MinSegments: 8,
	}
}

// GroundM converts the ground altitude to metres.
func (s Scenario) GroundM() float64 {
	return chapman.KmToM(s.GroundKm)
}

// TopM converts the integration ceiling to metres.
func (s Scenario) TopM() float64 {
	return chapman.KmToM(s.TopKm)
}

// Options maps the scenario's numeric knobs onto the integrator settings.
func (s Scenario) Options() tec.Options {
	return tec.Options{
		Tolerance:   s.Tolerance,
		MinSegments: s.MinSegments,
		MaxDepth:    s.MaxDepth,
	}
}

// ToProfile builds the Chapman layer in SI units, validating the
// ground-independent invariants.  The ground-relative peak check happens in
// Solve below where the ground altitude is known.
func (s Scenario) ToProfile() (*chapman.Profile, error) {
	return chapman.New(s.Nm, chapman.KmToM(s.HmKm), chapman.KmToM(s.HScaleKm), s.ChiDeg)
}

// Summary renders the scenario on one line.
func (s Scenario) Summary() string {
	return fmt.Sprintf("nm=%.4e hm=%.1f km H=%.1f km chi=%.1f deg ground=%.1f km top=%.1f km",
		s.Nm, s.HmKm, s.HScaleKm, s.ChiDeg, s.GroundKm, s.TopKm)
}
