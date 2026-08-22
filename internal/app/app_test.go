package app

import (
	"bytes"
	"strings"
	"testing"
)

func TestCLIProfilePrintsPeakAndTEC(t *testing.T) {
	var out, errOut bytes.Buffer
	code := Run([]string{"profile", "../../example/noon-f2.json"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("profile exit = %d, stderr: %s", code, errOut.String())
	}
	text := out.String()
	for _, want := range []string{"Peak", "TEC", "TECU", "peak"} {
		if !strings.Contains(text, want) {
			t.Errorf("profile output is missing %q:\n%s", want, text)
		}
	}
	if !strings.Contains(text, "300.0 km") {
		t.Errorf("profile output should mention the 300 km peak:\n%s", text)
	}
}

func TestCLIInvalidInputStderrNonZero(t *testing.T) {
	// Missing file must fail loudly.
	var out, errOut bytes.Buffer
	code := Run([]string{"profile", "../../example/no-such-file.json"}, strings.NewReader(""), &out, &errOut)
	if code == 0 {
		t.Error("profile with a missing file must exit non-zero")
	}
	if errOut.Len() == 0 {
		t.Error("profile with a missing file must write to stderr")
	}

	// A scenario with Nm = 0 must fail with a validation message.
	out.Reset()
	errOut.Reset()
	code = Run([]string{"profile", "-"}, strings.NewReader(`{"nm":0,"hm_km":300,"h_km":70}`), &out, &errOut)
	if code == 0 {
		t.Error("profile with Nm=0 must exit non-zero")
	}
	if !strings.Contains(errOut.String(), "Nm") {
		t.Errorf("stderr should mention Nm, got: %s", errOut.String())
	}

	// An unknown subcommand must fail.
	out.Reset()
	errOut.Reset()
	code = Run([]string{"frobnicate"}, strings.NewReader(""), &out, &errOut)
	if code == 0 {
		t.Error("unknown subcommand must exit non-zero")
	}
}

func TestCLICompareReportsAllPass(t *testing.T) {
	var out, errOut bytes.Buffer
	code := Run([]string{"compare", "../../example/noon-f2.json"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("compare exit = %d, stderr: %s", code, errOut.String())
	}
	if strings.Count(out.String(), "[PASS]") != 4 {
		t.Errorf("compare should report 4 [PASS] rules, got:\n%s", out.String())
	}
}

func TestCLISampleTableShape(t *testing.T) {
	var out, errOut bytes.Buffer
	code := Run([]string{"sample", "../../example/noon-f2.json", "-steps=5"},
		strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("sample exit = %d, stderr: %s", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 6 { // header + 5 rows
		t.Errorf("sample with -steps=5 should print 6 lines, got %d:\n%s", len(lines), out.String())
	}
}
