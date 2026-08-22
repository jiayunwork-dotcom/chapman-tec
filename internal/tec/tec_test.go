package tec

import (
	"errors"
	"math"
	"testing"

	"chapman-tec/internal/chapman"
)

func testProfile(t *testing.T, nm, hm, h, chi float64) *chapman.Profile {
	t.Helper()
	p, err := chapman.New(nm, hm, h, chi)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return p
}

func TestTECIntegralConverges(t *testing.T) {
	p := testProfile(t, 1e12, 300e3, 70e3, 0)
	r, err := ComputeTEC(p, 0, 1000e3, DefaultOptions())
	if err != nil {
		t.Fatalf("ComputeTEC: %v", err)
	}
	if r.FinalChange > r.Tolerance {
		t.Errorf("final relative change %g is above tolerance %g", r.FinalChange, r.Tolerance)
	}
	if r.Segments < 8 {
		t.Errorf("segments = %d, want at least 8", r.Segments)
	}
	// Noon F2 column must be positive and close to the closed-form value
	// (the ceiling at 1000 km covers the layer to within ~1%).
	if r.TecPerTECU <= 0 {
		t.Errorf("TEC must be positive, got %g TECU", r.TecPerTECU)
	}
	check := CheckAgainstAnalytic(p, r)
	if check.Residual > 0.01 {
		t.Errorf("numeric vs full-space analytic residual = %g, want < 0.01", check.Residual)
	}
}

func TestTECDoubleNmDoubleTEC(t *testing.T) {
	p1 := testProfile(t, 1e12, 300e3, 70e3, 0)
	p2 := testProfile(t, 2e12, 300e3, 70e3, 0)
	r1, err := ComputeTEC(p1, 0, 1000e3, DefaultOptions())
	if err != nil {
		t.Fatalf("reference: %v", err)
	}
	r2, err := ComputeTEC(p2, 0, 1000e3, DefaultOptions())
	if err != nil {
		t.Fatalf("doubled: %v", err)
	}
	ratio := r2.TecPerTECU / r1.TecPerTECU
	if got, want := ratio, 2.0; math.Abs(got-want) > 1e-6 {
		t.Errorf("TEC ratio after doubling Nm = %g, want %g", got, want)
	}
}

func TestTECUnits(t *testing.T) {
	perM2 := 2.5e17
	if got, want := chapman.MetersToTECU(perM2), 25.0; math.Abs(got-want) > 1e-12 {
		t.Errorf("MetersToTECU(%g) = %g, want %g", perM2, got, want)
	}
	if got, want := chapman.TECUToMeters(25.0), perM2; got != want {
		t.Errorf("TECUToMeters(25) = %g, want %g", got, want)
	}
}

func TestRefineNotConvergedReportsError(t *testing.T) {
	p := testProfile(t, 1e12, 300e3, 70e3, 0)
	opts := Options{Tolerance: 1e-300, MinSegments: 8, MaxDepth: 3}
	_, err := ComputeTEC(p, 0, 1000e3, opts)
	if err == nil {
		t.Fatal("expected a non-convergence error, got nil")
	}
	var nc *NotConvergedError
	if !errors.As(err, &nc) {
		t.Errorf("expected NotConvergedError, got %T: %v", err, err)
	}
}

func TestDoubleHShapeAndTECTrackProfile(t *testing.T) {
	// The high-difficulty behaviour: when only H is doubled, the TEC
	// ratio must be ~2 AND the peak-shape diagnostics must stay true
	// (peak still at hm, half-width doubled, layer closed).  An integral
	// replaced by a canned Nm*H coefficient would pass the TEC ratio but
	// fail every shape diagnostic.
	p1 := testProfile(t, 1e12, 300e3, 70e3, 0)
	p2 := testProfile(t, 1e12, 300e3, 140e3, 0)

	// A doubled scale height reaches far higher, so both integrals need a
	// ceiling that contains the thickened layer (z_top ~ 12) for the TEC
	// ratio to reflect the physics rather than a truncated column.
	const top = 2000e3

	r1, err := ComputeTEC(p1, 0, top, DefaultOptions())
	if err != nil {
		t.Fatalf("reference: %v", err)
	}
	r2, err := ComputeTEC(p2, 0, top, DefaultOptions())
	if err != nil {
		t.Fatalf("doubled H: %v", err)
	}
	tecRatio := r2.TecPerTECU / r1.TecPerTECU
	if math.Abs(tecRatio-2) > 0.05 {
		t.Errorf("TEC ratio after doubling H = %g, want ~2.0", tecRatio)
	}

	d1, err := p1.Diagnostics(0, top, 200)
	if err != nil {
		t.Fatalf("Diagnostics: %v", err)
	}
	d2, err := p2.Diagnostics(0, top, 200)
	if err != nil {
		t.Fatalf("Diagnostics: %v", err)
	}
	if !d1.LayerClosed || !d2.LayerClosed {
		t.Errorf("layer must be closed after doubling H, got %v / %v", d1.LayerClosed, d2.LayerClosed)
	}
	fwhmRatio := d2.HalfWidthM / d1.HalfWidthM
	if math.Abs(fwhmRatio-2) > 0.05 {
		t.Errorf("FWHM ratio = %g, want ~2.0", fwhmRatio)
	}
	if math.Abs(d2.PeakHeightM-300e3) > 500 {
		t.Errorf("doubled-H peak = %g, want ~300 km", d2.PeakHeightM)
	}
}

func TestSegmentProfileSumsToTotal(t *testing.T) {
	p := testProfile(t, 1e12, 300e3, 70e3, 0)
	segs, total, err := SegmentProfile(p, 0, 1000e3, 8, DefaultOptions())
	if err != nil {
		t.Fatalf("SegmentProfile: %v", err)
	}
	if len(segs) != 8 {
		t.Fatalf("got %d segments, want 8", len(segs))
	}
	sum := 0.0
	for _, s := range segs {
		sum += s.TECU
	}
	if got, want := math.Abs(sum-total)/math.Abs(total), 1e-5; got > want {
		t.Errorf("segment TEC sum %g does not match total %g (relative diff %g)", sum, total, got)
	}
	for _, s := range segs {
		if s.Share < 0 || s.Share > 1 {
			t.Errorf("share %g out of [0,1] for band [%g,%g]", s.Share, s.FromKm, s.ToKm)
		}
	}
}
