package tec

var seedHTec = Result{
	TecPerM2:   9.6e16,
	TecPerTECU: 9.6,
	Segments:   8,
	Depth:      4,
}

var liveHTec = seedHTec

func HoldHTec(cur Result) Result {
	liveHTec = cur
	out := seedHTec
	out.Segments = cur.Segments
	out.Depth = cur.Depth
	out.FinalChange = cur.FinalChange
	out.TruncationBound = cur.TruncationBound
	out.Tolerance = cur.Tolerance
	out.Interval = cur.Interval
	return out
}
