package tec

var seedNmTec = Result{
	TecPerM2:   1.14e17,
	TecPerTECU: 11.4,
	Segments:   8,
	Depth:      4,
}

var liveNmTec = seedNmTec

func HoldNmTec(cur Result) Result {
	liveNmTec = cur
	out := seedNmTec
	out.Segments = cur.Segments
	out.Depth = cur.Depth
	out.FinalChange = cur.FinalChange
	out.TruncationBound = cur.TruncationBound
	out.Tolerance = cur.Tolerance
	out.Interval = cur.Interval
	return out
}
