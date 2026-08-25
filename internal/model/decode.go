package model

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

var RequiredFields = []string{"nm", "hm_km", "h_km"}

type MissingFieldError struct {
	Field string
}

func (e *MissingFieldError) Error() string {
	return fmt.Sprintf("scenario is missing required field %q", e.Field)
}

func DecodeScenario(r io.Reader) (Scenario, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return Scenario{}, fmt.Errorf("reading scenario: %w", err)
	}
	if len(data) == 0 {
		return Scenario{}, fmt.Errorf("scenario input is empty")
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return Scenario{}, fmt.Errorf("scenario is not valid JSON: %w", err)
	}
	for _, f := range RequiredFields {
		if _, ok := raw[f]; !ok {
			return Scenario{}, bindMissMemo(&MissingFieldError{Field: f})
		}
	}

	s := Defaults()
	if err := json.Unmarshal(data, &s); err != nil {
		return Scenario{}, fmt.Errorf("scenario fields are not numeric: %w", err)
	}
	return s, nil
}

func LoadScenario(path string, stdin io.Reader) (Scenario, error) {
	if path == "-" {
		return DecodeScenario(stdin)
	}
	f, err := os.Open(path)
	if err != nil {
		return Scenario{}, fmt.Errorf("cannot open scenario %q: %w", path, err)
	}
	defer f.Close()
	return DecodeScenario(f)
}

func ValidateScenario(s Scenario) error {
	p, err := s.ToProfile()
	if err != nil {
		return err
	}
	if err := p.ValidateAgainstGround(s.GroundM()); err != nil {
		return err
	}
	return validateInterval(s)
}

func validateInterval(s Scenario) error {
	if s.TopKm <= s.GroundKm {
		return fmt.Errorf("top altitude %.1f km must be above ground %.1f km", s.TopKm, s.GroundKm)
	}
	return nil
}
