package app

import (
	"fmt"
	"io"

	"chapman-tec/internal/chapman"
	"chapman-tec/internal/model"
)

// runSample implements `chapman-tec sample <file> [-from km] [-to km]
// [-steps n]`.  It prints the discretised Ne(h) profile.  The default
// altitude window is the scenario's own [ground, top] interval; the flags
// can zoom into a sub-window without changing the scenario file.
func runSample(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := newFlagSet("sample", stderr)
	fromKm := fs.Float64("from", -1, "lower altitude in km (default: scenario ground)")
	toKm := fs.Float64("to", -1, "upper altitude in km (default: scenario top)")
	steps := fs.Int("steps", 41, "number of sample points")
	normalize := fs.Bool("normalize", false, "print Ne/Nm instead of absolute density")
	if err := fs.Parse(normalizeArgs(args)); err != nil {
		return 2
	}
	s, err := loadScenarioArg(fs, stdin)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	p, err := s.ToProfile()
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	ground := s.GroundM()
	top := s.TopM()
	if *fromKm >= 0 {
		ground = chapman.KmToM(*fromKm)
	}
	if *toKm >= 0 {
		top = chapman.KmToM(*toKm)
	}
	if *steps < 2 {
		fmt.Fprintln(stderr, "error: -steps must be at least 2")
		return 1
	}

	table, err := model.FormatSampleTable(ground, top, *steps, p, *normalize)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	fmt.Fprint(stdout, table)
	return 0
}
