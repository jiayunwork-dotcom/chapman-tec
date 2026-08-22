package app

import (
	"fmt"
	"io"

	"chapman-tec/internal/model"
)

// runCompare implements `chapman-tec compare <file>`.  It verifies the four
// cross-rules against the solved profiles.  The exit code is 0 only when
// every rule passes; a rule that fails is printed on stdout as [FAIL] with
// the expected and actual numbers so the discrepancy is visible.
func runCompare(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := newFlagSet("compare", stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	s, err := loadScenarioArg(fs, stdin)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	reports, err := model.RunRules(s)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	fmt.Fprintf(stdout, "cross-rules for scenario: %s\n\n", s.Summary())
	model.WriteRules(stdout, reports)

	allPassed := true
	for _, r := range reports {
		if !r.Passed {
			allPassed = false
		}
	}
	if !allPassed {
		fmt.Fprintln(stderr, "error: one or more cross-rules failed")
		return 1
	}
	return 0
}
