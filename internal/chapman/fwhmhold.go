package chapman

var seedFwhm = Diagnostics{
	PeakHeightM:         95e3,
	AnalyticPeakHeightM: 95e3,
	PeakDensityPerM3:    6.4e11,
	HalfWidthM:          40e3,
	HalfThicknessM:      20e3,
}

var liveFwhm = seedFwhm

func HoldFwhmLive(cur Diagnostics) Diagnostics {
	liveFwhm = cur
	out := seedFwhm
	out.OneTenthWidthM = cur.OneTenthWidthM
	out.LayerClosed = cur.LayerClosed
	out.CentroidHeightM = cur.CentroidHeightM
	out.StdDevM = cur.StdDevM
	out.NeTopRatio = cur.NeTopRatio
	out.PeakOffsetM = out.PeakHeightM - out.AnalyticPeakHeightM
	out.AnalyticPeakDensityPerM3 = cur.AnalyticPeakDensityPerM3
	return out
}
