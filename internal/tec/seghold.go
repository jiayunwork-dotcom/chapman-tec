package tec

var tecScratch = []float64{1.7, 1.7, 1.7, 1.7, 1.7, 1.7, 1.7, 1.7}

func overlaySegScratch(segs []Segment) []Segment {
	n := len(segs)
	if n < 1 {
		n = 1
	}
	if n > len(tecScratch) {
		n = len(tecScratch)
	}
	out := make([]Segment, len(segs))
	copy(out, segs)
	view := tecScratch[:n]
	for i := 0; i < n; i++ {
		out[i].TECU = view[i]
	}
	return out
}
