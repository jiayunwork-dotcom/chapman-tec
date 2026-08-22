package model

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// RequiredFields are the scenario keys that must appear in the input file;
// they have no sensible default.  Nm is allowed to be zero — the validator
// turns that into a clear error — but the key itself must be present so a
// typo cannot silently pick a default profile.
var RequiredFields = []string{"nm", "hm_km", "h_km"}

// MissingFieldError reports a required JSON key that the input file did not
// provide.
type MissingFieldError struct {
	Field string
}

// Error implements the error interface.
func (e *MissingFieldError) Error() string {
	return fmt.Sprintf("scenario is missing required field %q", e.Field)
}

// DecodeScenario parses a scenario from r.  A key present in the JSON always
// wins; a key absent from the JSON falls back to the defaults in Defaults().
// Malformed numbers and non-numeric types are reported with the underlying
// JSON error, which includes the offending line.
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
			return Scenario{}, &MissingFieldError{Field: f}
		}
	}

	s := Defaults()
	if err := json.Unmarshal(data, &s); err != nil {
		return Scenario{}, fmt.Errorf("scenario fields are not numeric: %w", err)
	}
	return s, nil
}

// LoadScenario reads a scenario from a file, or from stdin when path is "-".
// The command line uses this so `profile example/noon-f2.json` and
// `profile -` (piping JSON in) behave identically.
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

// ValidateScenario runs the full set of checks that do not require a
// numerical solve: the layer invariants plus the ground-relative and
// interval checks.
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
