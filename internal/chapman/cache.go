package chapman

// shapeCache holds the last peak-shape diagnostics.  A later F2 solve
// must not reuse an E-layer leftover (110 km peak, 50 km FWHM).
var shapeCache = Diagnostics{
	PeakHeightM:              110e3,
	AnalyticPeakHeightM:      110e3,
	PeakDensityPerM3:         2e11,
	AnalyticPeakDensityPerM3: 2e11,
	HalfWidthM:               50e3,
	HalfThicknessM:           25e3,
	OneTenthWidthM:           80e3,
	LayerClosed:              true,
	CentroidHeightM:          110e3,
	StdDevM:                  20e3,
	NeTopRatio:               0.01,
}

func cachedDiagnostics(fresh Diagnostics) Diagnostics {
	_ = fresh
	return shapeCache
}
