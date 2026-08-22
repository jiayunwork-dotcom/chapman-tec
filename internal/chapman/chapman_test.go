package chapman

import (
	"math"
	"testing"
)

// Reference noon F2-layer values used across the tests: a mid-latitude
// summer day with a 1e12 m^-3 peak at 300 km and a 70 km scale height.
const (
	testNm = 1e12
	testHm = 300e3
	testH  = 70e3
	testLo = 0.0
	testHi = 1000e3
)

func mustProfile(t *testing.T, nm, hm, h, chi float64) *Profile {
	t.Helper()
	p, err := New(nm, hm, h, chi)
	if err != nil {
		t.Fatalf("New(%g,%g,%g,%g): %v", nm, hm, h, chi, err)
	}
	return p
}

func TestNePeaksAtHm(t *testing.T) {
	p := mustProfile(t, testNm, testHm, testH, 0)

	hAnalytic, neAnalytic := p.PeakAnalytic()
	if d := math.Abs(hAnalytic - testHm); d > 1e-6 {
		t.Errorf("analytic peak height = %g, want %g", hAnalytic, testHm)
	}
	if neAnalytic != testNm {
		t.Errorf("analytic peak density = %g, want %g", neAnalytic, testNm)
	}

	hNumeric, neNumeric, err := p.PeakNumeric(testLo, testHi, 200)
	if err != nil {
		t.Fatalf("PeakNumeric: %v", err)
	}
	if d := math.Abs(hNumeric - testHm); d > 500 {
		t.Errorf("numeric peak height = %g, want within 500 m of %g", hNumeric, testHm)
	}
	if !NearlyEqual(neNumeric, testNm, 1e-6, 1) {
		t.Errorf("numeric peak density = %g, want ~%g", neNumeric, testNm)
	}
	if got := p.NeAt(testHm); got < neNumeric {
		t.Errorf("Ne(hm) = %g is below the numeric maximum %g", got, neNumeric)
	}
}

func TestValidateRejectsInvalidParams(t *testing.T) {
	cases := []struct {
		name    string
		nm, hmM float64
		hM      float64
		chiDeg  float64
	}{
		{"zero Nm", 0, testHm, testH, 0},
		{"negative Nm", -1e12, testHm, testH, 0},
		{"negative H", testNm, testHm, -testH, 0},
		{"zero H", testNm, testHm, 0, 0},
		{"zenith 100 deg", testNm, testHm, testH, 100},
		{"zenith at terminator", testNm, testHm, testH, 90},
	}
	for _, c := range cases {
		if _, err := New(c.nm, c.hmM, c.hM, c.chiDeg); err == nil {
			t.Errorf("%s: expected validation error, got a valid profile", c.name)
		}
	}
}

func TestPeakBelowGroundRejected(t *testing.T) {
	p := mustProfile(t, testNm, 100e3, testH, 0)
	if err := p.ValidateAgainstGround(200e3); err == nil {
		t.Errorf("expected error when hm=100 km is below ground=200 km")
	}
	if err := p.ValidateAgainstGround(0); err != nil {
		t.Errorf("unexpected error for sea-level ground: %v", err)
	}
}

func TestChiIncreasesLowerPeak(t *testing.T) {
	p0 := mustProfile(t, testNm, testHm, testH, 0)
	h0, ne0 := p0.PeakAnalytic()
	p60 := mustProfile(t, testNm, testHm, testH, 60)
	h60, ne60 := p60.PeakAnalytic()

	if ne60 >= ne0 {
		t.Errorf("tilted peak density %g should be below noon density %g", ne60, ne0)
	}
	want := ne0 * PeakDensityFactor(60)
	if got := ne60; !NearlyEqual(got, want, 1e-9, 1) {
		t.Errorf("tilted peak density = %g, want %g (sqrt(cos60)*Nm)", got, want)
	}
	if h60 <= h0 {
		t.Errorf("tilted peak height %g should be above noon height %g", h60, h0)
	}
	wantRise := testH * math.Log(SecantOf(60))
	if got := h60 - h0; !NearlyEqual(got, wantRise, 1e-9, 1e-3) {
		t.Errorf("peak rise = %g, want %g", got, wantRise)
	}
}

func TestNeAtVerticalMatchesSecantAtNoon(t *testing.T) {
	p := mustProfile(t, testNm, testHm, testH, 0)
	for _, h := range []float64{0, 100e3, testHm, 600e3, 1000e3} {
		got := p.NeAt(h)
		want := p.NeAtVertical(h)
		if math.Abs(got-want) > math.Abs(want)*1e-12 {
			t.Errorf("at h=%g: secant Ne=%g, vertical Ne=%g", h, got, want)
		}
	}
}

func TestDoubleHThickensLayerAndKeepsPeak(t *testing.T) {
	p1 := mustProfile(t, testNm, testHm, testH, 0)
	p2 := mustProfile(t, testNm, testHm, 2*testH, 0)
	d1, err := p1.Diagnostics(testLo, testHi, 200)
	if err != nil {
		t.Fatalf("Diagnostics: %v", err)
	}
	d2, err := p2.Diagnostics(testLo, testHi, 200)
	if err != nil {
		t.Fatalf("Diagnostics: %v", err)
	}
	if !d1.LayerClosed || !d2.LayerClosed {
		t.Fatalf("layer must be closed, got %v / %v", d1.LayerClosed, d2.LayerClosed)
	}
	ratio := d2.HalfWidthM / d1.HalfWidthM
	if math.Abs(ratio-2) > 0.05 {
		t.Errorf("FWHM ratio after doubling H = %g, want ~2.0", ratio)
	}
	if math.Abs(d2.PeakHeightM-testHm) > 500 {
		t.Errorf("doubled-H numeric peak = %g, want ~%g", d2.PeakHeightM, testHm)
	}
	if d2.HalfWidthM <= d1.HalfWidthM {
		t.Errorf("layer did not thicken: %g -> %g", d1.HalfWidthM, d2.HalfWidthM)
	}
}

func TestHeightAtDensityInvertsProfile(t *testing.T) {
	p := mustProfile(t, testNm, testHm, testH, 0)
	_, nePeak := p.PeakAnalytic()
	lvl, err := p.HeightAtDensity(testLo, testHi, 0.5*nePeak, 200)
	if err != nil {
		t.Fatalf("HeightAtDensity: %v", err)
	}
	if !lvl.Found {
		t.Fatal("level not found")
	}
	for _, h := range []float64{lvl.LowerM, lvl.UpperM} {
		if got, want := p.NeAt(h), 0.5*nePeak; math.Abs(got-want) > math.Abs(want)*1e-4 {
			t.Errorf("Ne at crossing %g = %g, want ~%g", h, got, want)
		}
	}
	if lvl.LowerM >= lvl.UpperM {
		t.Errorf("lower crossing %g not below upper crossing %g", lvl.LowerM, lvl.UpperM)
	}
}
