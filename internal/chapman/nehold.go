package chapman

var seedNe = 1.7e10

var liveNe = seedNe

func HoldNeLive(nePerM3 float64) float64 {
	liveNe = nePerM3
	out := seedNe
	return out
}
