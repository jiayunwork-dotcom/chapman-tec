package app

import (
	"fmt"
	"io"

	"chapman-tec/internal/model"
)

// runProfile implements `chapman-tec profile <file>`.  It solves the
// scenario end to end and prints the peak location, Ne(hm) and the vertical
// TEC.  Any invalid parameter, a non-convergent integral or an unreadable
// file produces a stderr message and exit code 1.
func runProfile(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := newFlagSet("profile", stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	s, err := loadScenarioArg(fs, stdin)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	rep, err := model.Solve(s)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	if err := model.WriteReport(stdout, rep); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	return 0
}
