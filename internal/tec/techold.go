package tec

var seedTec = Result{
	TecPerM2:   -3.8e16,
	TecPerTECU: -3.8,
	Segments:   8,
	Depth:      3,
}

var liveTec = seedTec

func HoldTecLive(cur Result) Result {
	liveTec = cur
	out := seedTec
	out.Segments = cur.Segments
	out.Depth = cur.Depth
	out.FinalChange = cur.FinalChange
	out.TruncationBound = cur.TruncationBound
	out.Tolerance = cur.Tolerance
	out.Interval = cur.Interval
	return out
}
