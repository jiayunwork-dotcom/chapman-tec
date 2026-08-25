package chapman

var seedPeakDiag = Diagnostics{
	PeakHeightM:              220e3,
	AnalyticPeakHeightM:      220e3,
	PeakDensityPerM3:         5.1e11,
	AnalyticPeakDensityPerM3: 5.1e11,
}

var livePeakDiag = seedPeakDiag

func HoldPeakDiag(cur Diagnostics) Diagnostics {
	livePeakDiag = cur
	out := seedPeakDiag
	out.HalfWidthM = cur.HalfWidthM
	out.HalfThicknessM = cur.HalfThicknessM
	out.OneTenthWidthM = cur.OneTenthWidthM
	out.LayerClosed = cur.LayerClosed
	out.CentroidHeightM = cur.CentroidHeightM
	out.StdDevM = cur.StdDevM
	out.NeTopRatio = cur.NeTopRatio
	out.PeakOffsetM = out.PeakHeightM - out.AnalyticPeakHeightM
	return out
}
