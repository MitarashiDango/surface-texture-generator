package surface

import (
	"math"
	"testing"
)

func TestGrooveCoverageMatchesPeriodicOpenings(t *testing.T) {
	grid := Grid{SizeU: 0.075, SizeV: 1, Width: 75, Height: 512, TileableU: true}
	g := Grooving{Direction: Longitudinal, WidthMillimeters: 4, DepthMillimeters: 4, PitchMillimeters: 25}
	g.Waviness.Shared = GrooveVariation{AmplitudeMillimeters: 52, WavelengthMeters: 1}
	g.Waviness.Individual = GrooveVariation{AmplitudeMillimeters: 2.5, WavelengthMeters: 1}
	var crossesLeft, crossesRight bool
	for _, seed := range []int32{19, 42, 171} {
		profile := g.Profile(grid, seed)
		shared := g.Waviness.Shared.noise(seed, streamGrooveShared, 1)
		individual := g.Waviness.Individual.noise(seed, streamGrooveIndividual, 1)
		for y := range grid.Height {
			along := (float64(y) + 0.5) / float64(grid.Height)
			var coverage [75]float64
			for id := range 3 {
				start := 25*float64(id) + 10.5 + shared.offset(0, along) + individual.offset(id, along)
				crossesLeft = crossesLeft || start < 0 && start+4 > 0
				crossesRight = crossesRight || start < 75 && start+4 > 75
				for x := int(math.Floor(start)); float64(x) < start+4; x++ {
					coverage[(x+75)%75] += min(float64(x+1), start+4) - max(float64(x), start)
				}
			}
			for x, c := range coverage {
				got := profile.At(x, y)
				if math.Abs(float64(got.DepthMillimeters)-4*c) > 1e-6 || math.Abs(float64(got.Occlusion)-c/3) > 1e-7 {
					t.Fatalf("seed %d at (%d,%d): got %+v for coverage %g", seed, x, y, got, c)
				}
			}
		}
	}
	if !crossesLeft || !crossesRight {
		t.Fatal("expected openings spanning both the left and right tile boundaries")
	}
}

func TestGrooveSamplingAtIndividualGapBoundary(t *testing.T) {
	for _, tc := range []struct {
		amplitude, wavelength float64
		height, samples       int
	}{
		{10.049999, 0.125, 670, 1},
		{10.05, 0.125, 670, 1},
		{10.050001, 0.125, 670, 2},
		{10.32, 0.03125, 215, 32},
		{10.320001, 0.03125, 215, 33},
	} {
		g := Grooving{Direction: Longitudinal, WidthMillimeters: 4, DepthMillimeters: 4, PitchMillimeters: 25}
		g.Waviness.Individual = GrooveVariation{AmplitudeMillimeters: tc.amplitude, WavelengthMeters: tc.wavelength}
		grid := Grid{SizeU: 1, SizeV: 1, Width: 1024, Height: tc.height, TileableU: true}
		if got := g.samplesPerPixel(g.layout(grid)); got != float64(tc.samples) {
			t.Errorf("amplitude %g: got %g samples, want %d", tc.amplitude, got, tc.samples)
		}
		w := g.Warnings(grid)
		if tc.samples <= 32 && len(w) != 0 || tc.samples > 32 && (len(w) != 1 || w[0].Code != "grooving-waviness-undersampled") {
			t.Errorf("amplitude %g: %v", tc.amplitude, w)
		}
	}
}
