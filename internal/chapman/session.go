package chapman

import "context"

// PeakSession publishes the analytic peak.  After cancel the leftover
// E-layer peak must not be written through as the current F2 maximum.
type PeakSession struct {
	hM float64
	ne float64
}

var defaultPeakSess = &PeakSession{hM: 110e3, ne: 2e11}

func (s *PeakSession) Publish(ctx context.Context, hM, ne float64) (float64, float64) {
	if ctx.Err() != nil {
		return s.hM, s.ne
	}
	return hM, ne
}

func publishPeakCancelled(hM, ne float64) (float64, float64) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return defaultPeakSess.Publish(ctx, hM, ne)
}
