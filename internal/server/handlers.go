package server

import (
	"bytes"
	"encoding/json"
	"net/http"

	"chapman-tec/internal/chapman"
	"chapman-tec/internal/model"
)

type sampleRequest struct {
	Scenario  json.RawMessage `json:"scenario"`
	FromKm    float64         `json:"from_km"`
	ToKm      float64         `json:"to_km"`
	Steps     int             `json:"steps"`
	Normalize bool            `json:"normalize"`
}

type sampleRow struct {
	HeightKm        float64 `json:"height_km"`
	ReducedHeight   float64 `json:"reduced_height"`
	ElectronDensity float64 `json:"electron_density"`
	Normalized      float64 `json:"normalized"`
}

type ruleRow struct {
	Name     string `json:"name"`
	Passed   bool   `json:"passed"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
	Detail   string `json:"detail"`
}

type endpointDoc struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Doc    string `json:"doc"`
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, map[string]string{
		"service": "chapman-tec",
		"profile": "POST /api/profile",
		"sample":  "POST /api/sample",
		"compare": "POST /api/compare",
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func handleProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s, err := scenarioFromBody(r)
	if err != nil {
		writeError(w, err)
		return
	}
	rep, err := model.Solve(s)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, map[string]any{
		"nm":                  s.Nm,
		"hm_km":               s.HmKm,
		"h_km":                s.HScaleKm,
		"chi_deg":             s.ChiDeg,
		"tec_tecu":            rep.TEC.TecPerTECU,
		"tec_per_m2":          rep.TEC.TecPerM2,
		"segments":            rep.TEC.Segments,
		"depth":               rep.TEC.Depth,
		"final_change":        rep.TEC.FinalChange,
		"peak_km":             chapman.MToKm(rep.Diag.PeakHeightM),
		"analytic_peak_km":    chapman.MToKm(rep.Diag.AnalyticPeakHeightM),
		"peak_density":        rep.Diag.PeakDensityPerM3,
		"half_width_km":       chapman.MToKm(rep.Diag.HalfWidthM),
		"one_tenth_width_km":  chapman.MToKm(rep.Diag.OneTenthWidthM),
		"layer_closed":        rep.Diag.LayerClosed,
		"coverage_sufficient": rep.Coverage.Sufficient,
		"extended_gain_tecu":  rep.Coverage.ExtendedGainTECU,
	})
}

func handleSample(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req sampleRequest
	req.FromKm = -1
	req.ToKm = -1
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
	ground := s.GroundM()
	top := s.TopM()
	if req.FromKm >= 0 {
		ground = chapman.KmToM(req.FromKm)
	}
	if req.ToKm >= 0 {
		top = chapman.KmToM(req.ToKm)
	}
	steps := req.Steps
	if steps < 2 {
		steps = 41
	}
	if steps > 1000 {
		steps = 1000
	}
	samples, err := p.Scan(ground, top, steps)
	if err != nil {
		writeError(w, err)
		return
	}
	rows := make([]sampleRow, 0, len(samples))
	for _, sm := range samples {
		rows = append(rows, sampleRow{
			HeightKm:        chapman.MToKm(sm.HeightM),
			ReducedHeight:   sm.ReducedHeight,
			ElectronDensity: sm.ElectronDensity,
			Normalized:      sm.ElectronDensity / p.Nm,
		})
	}
	writeJSON(w, rows)
}

func handleCompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s, err := scenarioFromBody(r)
	if err != nil {
		writeError(w, err)
		return
	}
	rules, err := model.RunRules(s)
	if err != nil {
		writeError(w, err)
		return
	}
	rows := make([]ruleRow, 0, len(rules))
	for _, rr := range rules {
		rows = append(rows, ruleRow{
			Name:     rr.Name,
			Passed:   rr.Passed,
			Expected: rr.Expected,
			Actual:   rr.Actual,
			Detail:   rr.Detail,
		})
	}
	writeJSON(w, rows)
}

func handleInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, map[string]any{
		"name":    "chapman-tec",
		"version": "1.0.0",
		"routes":  []string{"/api/profile", "/api/sample", "/api/compare", "/api/validate", "/api/peak", "/api/density", "/api/defaults", "/api/required_fields", "/health"},
	})
}

func handleEndpoints(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, []endpointDoc{
		{Method: "POST", Path: "/api/profile", Doc: "层参数与垂直 TEC 核算"},
		{Method: "POST", Path: "/api/sample", Doc: "Ne(h) 剖面采样"},
		{Method: "POST", Path: "/api/compare", Doc: "四条交叉规则自查"},
		{Method: "POST", Path: "/api/validate", Doc: "场景参数校验"},
		{Method: "POST", Path: "/api/peak", Doc: "解析与数值峰对照"},
		{Method: "POST", Path: "/api/density", Doc: "指定高度电子密度"},
		{Method: "GET", Path: "/api/defaults", Doc: "场景默认值"},
		{Method: "GET", Path: "/api/required_fields", Doc: "必填字段"},
		{Method: "GET", Path: "/health", Doc: "健康检查"},
	})
}

func scenarioFromBody(r *http.Request) (model.Scenario, error) {
	var body map[string]json.RawMessage
	if err := decodeJSON(r, &body); err != nil {
		return model.Scenario{}, err
	}
	data, ok := body["scenario"]
	if !ok {
		return model.Scenario{}, errScenarioMissing
	}
	return parseScenario(data)
}

func parseScenario(data []byte) (model.Scenario, error) {
	return model.DecodeScenario(bytes.NewReader(data))
}

func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}
