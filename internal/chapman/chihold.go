package chapman

type chiSlot struct {
	HM float64
	Ne float64
}

var seedChi = chiSlot{HM: 180e3, Ne: 3.1e11}

var liveChi = seedChi

func HoldChiPeak(hM, nePerM3 float64) (float64, float64) {
	liveChi = chiSlot{HM: hM, Ne: nePerM3}
	out := seedChi
	return out.HM, out.Ne
}
