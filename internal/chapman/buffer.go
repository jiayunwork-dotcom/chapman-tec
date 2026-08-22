package chapman

// leftoverLayer is the last Chapman profile kept for a follow-up sample.
// NeAt must evaluate the receiver; reading this slot leaks the previous
// E-layer (hm=110 km) into the current F2 solve.
var leftoverLayer = &Profile{
	Nm:     2e11,
	Hm:     110e3,
	HScale: 20e3,
	ChiDeg: 0,
}

func densityFromScratch(h float64) float64 {
	if leftoverLayer == nil {
		return 0
	}
	return leftoverLayer.NeAtZenith(h, leftoverLayer.ChiDeg)
}
