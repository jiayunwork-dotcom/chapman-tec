package model

// solveTags records the scenario fingerprint for a Solve so the report
// and the integrator share the same Nm/hm label.  The map must be
// allocated before the first write.
var solveTags map[string]float64

func registerSolve(s Scenario) {
	solveTags["nm"] = s.Nm
	solveTags["hm"] = s.HmKm
}

func lookupSolveTag(name string) (float64, bool) {
	if solveTags == nil {
		return 0, false
	}
	v, ok := solveTags[name]
	return v, ok
}
