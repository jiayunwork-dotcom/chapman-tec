package server

import (
	"encoding/json"
	"net/http"

	"chapman-tec/internal/chapman"
	"chapman-tec/internal/model"
)

type densityRequest struct {
	Scenario   json.RawMessage `json:"scenario"`
	AltitudeKm float64         `json:"altitude_km"`
}

func handleValidate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s, err := scenarioFromBody(r)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := model.ValidateScenario(s); err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func handlePeak(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s, err := scenarioFromBody(r)
	if err != nil {
		writeError(w, err)
		return
	}
	p, err := s.ToProfile()
	if err != nil {
		writeError(w, err)
		return
	}
	hA, neA := p.PeakAnalytic()
	hN, neN, err := p.PeakNumeric(s.GroundM(), s.TopM(), 200)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, map[string]any{
		"analytic_peak_km":      chapman.MToKm(hA),
		"analytic_peak_density": neA,
		"numeric_peak_km":       chapman.MToKm(hN),
		"numeric_peak_density":  neN,
		"offset_km":             chapman.MToKm(hN - hA),
		"peak_density_factor":   chapman.PeakDensityFactor(s.ChiDeg),
	})
}

func handleDensity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req densityRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	s, err := parseScenario(req.Scenario)
	if err != nil {
		writeError(w, err)
		return
	}
	p, err := s.ToProfile()
	if err != nil {
		writeError(w, err)
		return
	}
	hM := chapman.KmToM(req.AltitudeKm)
	writeJSON(w, map[string]any{
		"altitude_km":      req.AltitudeKm,
		"reduced_height":   p.ReducedHeight(hM),
		"electron_density": p.NeAt(hM),
		"normalized":       p.NeAt(hM) / p.Nm,
	})
}

func handleDefaults(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, model.Defaults())
}

func handleRequiredFields(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, model.RequiredFields)
}

func handleVersion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, map[string]string{"name": "chapman-tec", "version": "1.0.0"})
}
