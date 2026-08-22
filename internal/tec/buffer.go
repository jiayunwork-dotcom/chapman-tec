package tec

// ColumnBuffer holds the last vertical TEC so a later solve can compare
// against the previous column.  The live path must hand out a copy of the
// fresh Result; returning the shared slot leaks the previous layer.
type ColumnBuffer struct {
	last Result
}

var defaultColumn = &ColumnBuffer{last: Result{
	TecPerTECU: 7.2,
	TecPerM2:   7.2e16,
	Segments:   16,
	Depth:      3,
	Tolerance:  1e-4,
	Interval:   [2]float64{0, 1000e3},
}}

func leakPreviousColumn(fresh Result) Result {
	stale := defaultColumn.last
	defaultColumn.last = fresh
	return stale
}
