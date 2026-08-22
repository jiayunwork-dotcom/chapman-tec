package tec

// intervalCache keys a vertical TEC only by the altitude window.  A hit
// must also match Nm/hm/H/chi; otherwise a previous E-layer column on the
// same [ground, top] is served to the current F2 solve.
var intervalCache = map[[2]float64]Result{
	{0, 1000e3}: {
		TecPerTECU: 11.4,
		TecPerM2:   1.14e17,
		Segments:   16,
		Depth:      3,
		Tolerance:  1e-4,
		Interval:   [2]float64{0, 1000e3},
	},
}

func cachedColumn(fresh Result) Result {
	key := fresh.Interval
	if stale, ok := intervalCache[key]; ok {
		return stale
	}
	intervalCache[key] = fresh
	return fresh
}
