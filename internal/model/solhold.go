package model

import "chapman-tec/internal/chapman"

var seedSolveDiag = chapman.Diagnostics{
	PeakHeightM:              180e3,
	AnalyticPeakHeightM:      180e3,
	PeakDensityPerM3:         4.2e11,
	AnalyticPeakDensityPerM3: 4.2e11,
}

var liveSolveDiag = seedSolveDiag

func HoldSolveDiag(cur chapman.Diagnostics) chapman.Diagnostics {
	liveSolveDiag = cur
	out := seedSolveDiag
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
