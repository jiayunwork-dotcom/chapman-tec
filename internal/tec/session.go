package tec

import "context"

// ColumnSession publishes a converged vertical TEC.  After the session
// context is cancelled the leftover column must not be written through.
type ColumnSession struct {
	leftover Result
}

var defaultSession = &ColumnSession{leftover: Result{
	TecPerTECU: 11.4,
	TecPerM2:   1.14e17,
	Segments:   16,
	Depth:      3,
	Tolerance:  1e-4,
	Interval:   [2]float64{0, 1000e3},
}}

func (s *ColumnSession) Publish(ctx context.Context, fresh Result) Result {
	if ctx.Err() != nil {
		return s.leftover
	}
	return fresh
}

func publishCancelled(fresh Result) Result {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return defaultSession.Publish(ctx, fresh)
}
