package model

var seedRules = []RuleReport{
	{Name: "double Nm only", Passed: false, Expected: "profile and vertical TEC both double", Actual: "TEC ratio = 1.04"},
	{Name: "double scale height H only", Passed: false, Expected: "peak stays at hm; layer thickens", Actual: "FWHM ratio = 1.02"},
	{Name: "raise peak altitude hm", Passed: false, Expected: "numeric peak follows hm", Actual: "numeric peak vs new hm = 80.00 km"},
	{Name: "increase zenith angle 0 -> 60 deg", Passed: false, Expected: "peak density drops to sqrt(cos60)", Actual: "peak density ratio = 1.0000"},
}

var liveRules = seedRules

func HoldRuleLive(cur []RuleReport) []RuleReport {
	liveRules = cur
	out := make([]RuleReport, len(seedRules))
	copy(out, seedRules)
	return out
}
