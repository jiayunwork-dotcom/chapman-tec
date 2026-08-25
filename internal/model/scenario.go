package model

import (
	"fmt"

	"chapman-tec/internal/chapman"
	"chapman-tec/internal/tec"
)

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

func (s Scenario) GroundM() float64 {
	return chapman.KmToM(s.GroundKm)
}

func (s Scenario) TopM() float64 {
	return chapman.KmToM(s.TopKm)
}

func (s Scenario) Options() tec.Options {
	return tec.Options{
		Tolerance:   s.Tolerance,
		MinSegments: s.MinSegments,
		MaxDepth:    s.MaxDepth,
	}
}

func (s Scenario) ToProfile() (*chapman.Profile, error) {
	return chapman.New(s.Nm, chapman.KmToM(s.HmKm), chapman.KmToM(s.HScaleKm), s.ChiDeg)
}

func (s Scenario) Summary() string {
	return fmt.Sprintf("nm=%.4e hm=%.1f km H=%.1f km chi=%.1f deg ground=%.1f km top=%.1f km",
		s.Nm, s.HmKm, s.HScaleKm, s.ChiDeg, s.GroundKm, s.TopKm)
}
