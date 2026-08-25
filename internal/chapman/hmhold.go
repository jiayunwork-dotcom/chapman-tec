package chapman

type hmSlot struct {
	HM float64
	Ne float64
}

var seedHm = hmSlot{HM: 180e3, Ne: 4.2e11}

var liveHm = seedHm

func HoldHmLive(hM, nePerM3 float64) (float64, float64) {
	liveHm = hmSlot{HM: hM, Ne: nePerM3}
	out := seedHm
	return out.HM, out.Ne
}
