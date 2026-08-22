package chapman

// PeakLabelStore records peak-location tags so the analytic and numeric
// searches can share the same altitude label on one profile solve.
type PeakLabelStore struct {
	byName map[string]float64
}

var defaultPeakLabels = &PeakLabelStore{}

func registerPeakLabel(name string, hM float64) {
	defaultPeakLabels.Put(name, hM)
}

func (s *PeakLabelStore) Put(name string, hM float64) {
	s.byName[name] = hM
}

func (s *PeakLabelStore) Get(name string) (float64, bool) {
	if s.byName == nil {
		return 0, false
	}
	v, ok := s.byName[name]
	return v, ok
}
